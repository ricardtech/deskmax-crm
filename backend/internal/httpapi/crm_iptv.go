package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (s *Server) recordAudit(ctx context.Context, tenantID, actorID, actorName, action, entityType, entityID string, details map[string]any) {
	if s.crm == nil || s.crm.Pool == nil {
		return
	}
	raw, _ := json.Marshal(details)
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	_, _ = s.crm.Pool.Exec(ctx, `
		INSERT INTO audit_logs (tenant_id, actor_id, actor_name, action, entity_type, entity_id, details)
		VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7::jsonb)`,
		tenantID, actorID, actorName, action, entityType, entityID, string(raw))
}

func (s *Server) handleRadar(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	hours := 2
	if hStr := strings.TrimSpace(r.URL.Query().Get("hours")); hStr != "" {
		if parsed, err := strconv.Atoi(hStr); err == nil && parsed > 0 && parsed <= 720 {
			hours = parsed
		}
	}
	cutoff := time.Now().UTC().Add(-time.Duration(hours) * time.Hour)
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT t.id::text, t.protocol, t.status, coalesce(t.last_message, ''), t.last_message_at,
		       c.id::text, c.name, c.number, coalesce(q.name, 'Sem Fila')
		FROM tickets t
		JOIN contacts c ON c.id = t.contact_id
		LEFT JOIN queues q ON q.id = t.queue_id
		WHERE t.tenant_id = $1::uuid AND t.status != 'closed' AND t.last_message_at <= $2
		ORDER BY t.last_message_at ASC LIMIT 100`, p.Tenant.ID, cutoff)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao consultar radar")
		return
	}
	defer rows.Close()
	items := make([]map[string]any, 0, 16)
	for rows.Next() {
		var id, proto, status, lastMsg, contactID, contactName, contactNumber, queueName string
		var lastAt time.Time
		if err := rows.Scan(&id, &proto, &status, &lastMsg, &lastAt, &contactID, &contactName, &contactNumber, &queueName); err == nil {
			idleHours := int(time.Since(lastAt).Hours())
			items = append(items, map[string]any{
				"ticketId":      id,
				"protocol":      proto,
				"status":        status,
				"lastMessage":   lastMsg,
				"lastMessageAt": lastAt,
				"idleHours":     idleHours,
				"contactId":     contactID,
				"contactName":   contactName,
				"contactNumber": contactNumber,
				"queueName":     queueName,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "hours": hours, "items": items})
}

func (s *Server) handleImportContacts(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Contacts []struct {
			Name     string  `json:"name"`
			Number   string  `json:"number"`
			Email    *string `json:"email"`
			Document *string `json:"document"`
		} `json:"contacts"`
	}
	if err := decodeJSONBody(w, r, 2<<20, &req, false); err != nil || len(req.Contacts) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "lista de contatos obrigatória")
		return
	}
	imported, skipped := 0, 0
	for _, c := range req.Contacts {
		name := strings.TrimSpace(c.Name)
		num := strings.TrimSpace(c.Number)
		if name == "" || num == "" {
			skipped++
			continue
		}
		var exists bool
		_ = s.crm.Pool.QueryRow(r.Context(), `SELECT exists(SELECT 1 FROM contacts WHERE tenant_id = $1::uuid AND number = $2)`, p.Tenant.ID, num).Scan(&exists)
		if exists {
			skipped++
			continue
		}
		_, err := s.crm.Pool.Exec(r.Context(), `
			INSERT INTO contacts (tenant_id, name, number, email, document)
			VALUES ($1::uuid, $2, $3, $4, $5)`, p.Tenant.ID, name, num, c.Email, c.Document)
		if err != nil {
			skipped++
			continue
		}
		imported++
	}
	s.recordAudit(r.Context(), p.Tenant.ID, p.User.ID, p.User.Name, "import", "contacts", "", map[string]any{"imported": imported, "skipped": skipped})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "imported": imported, "skipped": skipped})
}

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, name, category, price::float8, billing_cycle, screens, coalesce(description, ''), is_active, created_at
		FROM products WHERE tenant_id = $1::uuid ORDER BY price ASC, name ASC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar planos/produtos")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 16)
	for rows.Next() {
		var id, name, category, cycle, desc string
		var price float64
		var screens int
		var active bool
		var createdAt time.Time
		if err := rows.Scan(&id, &name, &category, &price, &cycle, &screens, &desc, &active, &createdAt); err == nil {
			list = append(list, map[string]any{
				"id":           id,
				"name":         name,
				"category":     category,
				"price":        price,
				"billingCycle": cycle,
				"screens":      screens,
				"description":  desc,
				"isActive":     active,
				"createdAt":    createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "products": list})
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name         string  `json:"name"`
		Category     string  `json:"category"`
		Price        float64 `json:"price"`
		BillingCycle string  `json:"billingCycle"`
		Screens      int     `json:"screens"`
		Description  string  `json:"description"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome do plano obrigatório")
		return
	}
	if req.Screens <= 0 {
		req.Screens = 1
	}
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO products (tenant_id, name, category, price, billing_cycle, screens, description)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		RETURNING id::text`,
		p.Tenant.ID, strings.TrimSpace(req.Name), defaultString(req.Category, "iptv"), req.Price, defaultString(req.BillingCycle, "mensal"), req.Screens, strings.TrimSpace(req.Description)).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar plano")
		return
	}
	s.recordAudit(r.Context(), p.Tenant.ID, p.User.ID, p.User.Name, "create", "product", id, map[string]any{"name": req.Name})
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Name         *string  `json:"name"`
		Category     *string  `json:"category"`
		Price        *float64 `json:"price"`
		BillingCycle *string  `json:"billingCycle"`
		Screens      *int     `json:"screens"`
		Description  *string  `json:"description"`
		IsActive     *bool    `json:"isActive"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `
		UPDATE products SET
			name = coalesce($1, name),
			category = coalesce($2, category),
			price = coalesce($3, price),
			billing_cycle = coalesce($4, billing_cycle),
			screens = coalesce($5, screens),
			description = coalesce($6, description),
			is_active = coalesce($7, is_active),
			updated_at = NOW()
		WHERE id = $8::uuid AND tenant_id = $9::uuid`,
		req.Name, req.Category, req.Price, req.BillingCycle, req.Screens, req.Description, req.IsActive, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "plano não encontrado")
		return
	}
	s.recordAudit(r.Context(), p.Tenant.ID, p.User.ID, p.User.Name, "update", "product", id, nil)
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM products WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "plano não encontrado")
		return
	}
	s.recordAudit(r.Context(), p.Tenant.ID, p.User.ID, p.User.Name, "delete", "product", id, nil)
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT t.id::text, t.title, coalesce(t.description, ''), t.status, t.priority, t.due_at, t.completed_at,
		       t.contact_id::text, coalesce(c.name, ''), t.created_at
		FROM tasks t
		LEFT JOIN contacts c ON c.id = t.contact_id
		WHERE t.tenant_id = $1::uuid
		ORDER BY (CASE WHEN t.status = 'done' THEN 1 ELSE 0 END) ASC, t.due_at ASC NULLS LAST, t.created_at DESC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar tarefas")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 16)
	for rows.Next() {
		var id, title, desc, status, priority, contactName string
		var contactID *string
		var dueAt, completedAt *time.Time
		var createdAt time.Time
		if err := rows.Scan(&id, &title, &desc, &status, &priority, &dueAt, &completedAt, &contactID, &contactName, &createdAt); err == nil {
			list = append(list, map[string]any{
				"id":          id,
				"title":       title,
				"description": desc,
				"status":      status,
				"priority":    priority,
				"dueAt":       dueAt,
				"completedAt": completedAt,
				"contactId":   contactID,
				"contactName": contactName,
				"createdAt":   createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "tasks": list})
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Priority    string  `json:"priority"`
		ContactID   *string `json:"contactId"`
		DueAt       *string `json:"dueAt"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "título obrigatório")
		return
	}
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO tasks (tenant_id, contact_id, assigned_user_id, title, description, priority, due_at)
		VALUES ($1::uuid, NULLIF($2, '')::uuid, $3::uuid, $4, $5, $6, NULLIF($7, '')::timestamptz)
		RETURNING id::text`,
		p.Tenant.ID, ptrStr(req.ContactID), p.User.ID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description), defaultString(req.Priority, "normal"), ptrStr(req.DueAt)).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar tarefa")
		return
	}
	s.recordAudit(r.Context(), p.Tenant.ID, p.User.ID, p.User.Name, "create", "task", id, map[string]any{"title": req.Title})
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		Priority    *string `json:"priority"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `
		UPDATE tasks SET
			title = coalesce($1, title),
			description = coalesce($2, description),
			status = coalesce($3, status),
			priority = coalesce($4, priority),
			completed_at = CASE WHEN $3 = 'done' THEN NOW() WHEN $3 = 'pending' THEN NULL ELSE completed_at END,
			updated_at = NOW()
		WHERE id = $5::uuid AND tenant_id = $6::uuid`,
		req.Title, req.Description, req.Status, req.Priority, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "tarefa não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM tasks WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "tarefa não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleCreateKanbanLane(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Title    string `json:"title"`
		Color    string `json:"color"`
		Position int    `json:"position"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "título da etapa obrigatório")
		return
	}
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO kanban_lanes (tenant_id, title, color, position)
		VALUES ($1::uuid, $2, $3, $4) RETURNING id::text`,
		p.Tenant.ID, strings.TrimSpace(req.Title), defaultString(req.Color, "#3b82f6"), req.Position).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar etapa")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleUpdateKanbanLane(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Title    *string `json:"title"`
		Color    *string `json:"color"`
		Position *int    `json:"position"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `
		UPDATE kanban_lanes SET
			title = coalesce($1, title),
			color = coalesce($2, color),
			position = coalesce($3, position),
			updated_at = NOW()
		WHERE id = $4::uuid AND tenant_id = $5::uuid`,
		req.Title, req.Color, req.Position, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "etapa não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleDeleteKanbanLane(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM kanban_lanes WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "etapa não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListTags(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `SELECT id::text, name, color FROM tags WHERE tenant_id = $1::uuid ORDER BY name ASC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar tags")
		return
	}
	defer rows.Close()
	list := make([]map[string]string, 0, 16)
	for rows.Next() {
		var id, name, color string
		if err := rows.Scan(&id, &name, &color); err == nil {
			list = append(list, map[string]string{"id": id, "name": name, "color": color})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "tags": list})
}

func (s *Server) handleCreateTag(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := decodeJSONBody(w, r, 8<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome da tag obrigatório")
		return
	}
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO tags (tenant_id, name, color) VALUES ($1::uuid, $2, $3) RETURNING id::text`,
		p.Tenant.ID, strings.TrimSpace(req.Name), defaultString(req.Color, "#10b981")).Scan(&id)
	if err != nil {
		writeError(w, http.StatusConflict, "conflict", "tag já existe")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleUpdateTag(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Name  *string `json:"name"`
		Color *string `json:"color"`
	}
	if err := decodeJSONBody(w, r, 8<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `
		UPDATE tags SET name = coalesce($1, name), color = coalesce($2, color), updated_at = NOW()
		WHERE id = $3::uuid AND tenant_id = $4::uuid`, req.Name, req.Color, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "tag não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleDeleteTag(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM tags WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "tag não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListAIAgents(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, name, role_key, model, temperature::float8, system_prompt, is_active
		FROM ai_agents WHERE tenant_id = $1::uuid ORDER BY created_at DESC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar agentes")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 8)
	for rows.Next() {
		var id, name, roleKey, model, prompt string
		var temp float64
		var active bool
		if err := rows.Scan(&id, &name, &roleKey, &model, &temp, &prompt, &active); err == nil {
			list = append(list, map[string]any{
				"id": id, "name": name, "roleKey": roleKey, "model": model, "temperature": temp, "systemPrompt": prompt, "isActive": active,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "agents": list})
}

func (s *Server) handleCreateAIAgent(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name         string  `json:"name"`
		RoleKey      string  `json:"roleKey"`
		Model        string  `json:"model"`
		Temperature  float64 `json:"temperature"`
		SystemPrompt string  `json:"systemPrompt"`
	}
	if err := decodeJSONBody(w, r, 32<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.SystemPrompt) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome e prompt obrigatórios")
		return
	}
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO ai_agents (tenant_id, name, role_key, model, temperature, system_prompt)
		VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id::text`,
		p.Tenant.ID, strings.TrimSpace(req.Name), defaultString(req.RoleKey, "sales"), defaultString(req.Model, "gemini-2.5-flash"), req.Temperature, strings.TrimSpace(req.SystemPrompt)).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar agente")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleDeleteAIAgent(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM ai_agents WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "agente não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListAIFollowups(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, name, delay_minutes, message_template, is_active
		FROM ai_followups WHERE tenant_id = $1::uuid ORDER BY delay_minutes ASC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar follow-ups")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 8)
	for rows.Next() {
		var id, name, tpl string
		var delay int
		var active bool
		if err := rows.Scan(&id, &name, &delay, &tpl, &active); err == nil {
			list = append(list, map[string]any{
				"id": id, "name": name, "delayMinutes": delay, "messageTemplate": tpl, "isActive": active,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "followups": list})
}

func (s *Server) handleCreateAIFollowup(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name            string `json:"name"`
		DelayMinutes    int    `json:"delayMinutes"`
		MessageTemplate string `json:"messageTemplate"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.MessageTemplate) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome e mensagem obrigatórios")
		return
	}
	if req.DelayMinutes <= 0 {
		req.DelayMinutes = 120
	}
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO ai_followups (tenant_id, name, delay_minutes, message_template)
		VALUES ($1::uuid, $2, $3, $4) RETURNING id::text`,
		p.Tenant.ID, strings.TrimSpace(req.Name), req.DelayMinutes, strings.TrimSpace(req.MessageTemplate)).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar follow-up")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleDeleteAIFollowup(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM ai_followups WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "follow-up não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListWebhooks(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, name, url, events, is_active, created_at
		FROM webhooks WHERE tenant_id = $1::uuid ORDER BY created_at DESC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar webhooks")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 8)
	for rows.Next() {
		var id, name, urlStr string
		var events json.RawMessage
		var active bool
		var createdAt time.Time
		if err := rows.Scan(&id, &name, &urlStr, &events, &active, &createdAt); err == nil {
			list = append(list, map[string]any{
				"id": id, "name": name, "url": urlStr, "events": events, "isActive": active, "createdAt": createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "webhooks": list})
}

func (s *Server) handleCreateWebhook(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name   string   `json:"name"`
		URL    string   `json:"url"`
		Secret string   `json:"secret"`
		Events []string `json:"events"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.URL) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome e URL obrigatórios")
		return
	}
	if len(req.Events) == 0 {
		req.Events = []string{"*"}
	}
	evRaw, _ := json.Marshal(req.Events)
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO webhooks (tenant_id, name, url, secret, events)
		VALUES ($1::uuid, $2, $3, NULLIF($4, ''), $5::jsonb) RETURNING id::text`,
		p.Tenant.ID, strings.TrimSpace(req.Name), strings.TrimSpace(req.URL), strings.TrimSpace(req.Secret), string(evRaw)).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar webhook")
		return
	}
	s.recordAudit(r.Context(), p.Tenant.ID, p.User.ID, p.User.Name, "create", "webhook", id, map[string]any{"name": req.Name})
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleDeleteWebhook(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM webhooks WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "webhook não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListAPITokens(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, name, token_prefix, last_used_at, created_at
		FROM api_tokens WHERE tenant_id = $1::uuid ORDER BY created_at DESC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar API tokens")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 8)
	for rows.Next() {
		var id, name, prefix string
		var lastUsed *time.Time
		var createdAt time.Time
		if err := rows.Scan(&id, &name, &prefix, &lastUsed, &createdAt); err == nil {
			list = append(list, map[string]any{
				"id": id, "name": name, "tokenPrefix": prefix, "lastUsedAt": lastUsed, "createdAt": createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "tokens": list})
}

func (s *Server) handleCreateAPIToken(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSONBody(w, r, 8<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome do token obrigatório")
		return
	}
	buf := make([]byte, 24)
	_, _ = rand.Read(buf)
	rawToken := "dmk_" + hex.EncodeToString(buf)
	prefix := rawToken[:12] + "..."
	sum := sha256.Sum256([]byte(rawToken))
	hash := hex.EncodeToString(sum[:])

	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO api_tokens (tenant_id, name, token_prefix, token_hash)
		VALUES ($1::uuid, $2, $3, $4) RETURNING id::text`,
		p.Tenant.ID, strings.TrimSpace(req.Name), prefix, hash).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao gerar token")
		return
	}
	s.recordAudit(r.Context(), p.Tenant.ID, p.User.ID, p.User.Name, "create", "api_token", id, map[string]any{"name": req.Name})
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id, "token": rawToken, "tokenPrefix": prefix})
}

func (s *Server) handleDeleteAPIToken(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM api_tokens WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "token não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, actor_name, action, entity_type, coalesce(entity_id, ''), details, created_at
		FROM audit_logs WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 200`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao consultar audit log")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 32)
	for rows.Next() {
		var id, actorName, action, entityType, entityID string
		var details json.RawMessage
		var createdAt time.Time
		if err := rows.Scan(&id, &actorName, &action, &entityType, &entityID, &details, &createdAt); err == nil {
			list = append(list, map[string]any{
				"id": id, "actorName": actorName, "action": action, "entityType": entityType, "entityId": entityID, "details": details, "createdAt": createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "logs": list})
}

func (s *Server) handleListAuthSessions(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, coalesce(user_agent, ''), coalesce(ip_address, ''), refresh_expires_at, created_at
		FROM auth_sessions
		WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND revoked_at IS NULL AND refresh_expires_at > NOW()
		ORDER BY created_at DESC LIMIT 20`, p.Tenant.ID, p.User.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar sessões")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 8)
	for rows.Next() {
		var id, ua, ip string
		var exp, createdAt time.Time
		if err := rows.Scan(&id, &ua, &ip, &exp, &createdAt); err == nil {
			list = append(list, map[string]any{
				"id": id, "userAgent": ua, "ipAddress": ip, "expiresAt": exp, "createdAt": createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "sessions": list})
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
