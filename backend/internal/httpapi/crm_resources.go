package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ricardtech/deskmax-crm/backend/internal/crm"
)

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}

	var m crm.DashboardMetrics
	_ = s.crm.Pool.QueryRow(r.Context(), `
		SELECT
			count(*) FILTER (WHERE status = 'open'),
			count(*) FILTER (WHERE status = 'pending'),
			count(*) FILTER (WHERE status = 'closed'),
			count(*) FILTER (WHERE is_ai_handled = true AND status != 'closed')
		FROM tickets WHERE tenant_id = $1::uuid`, p.Tenant.ID).
		Scan(&m.OpenTickets, &m.PendingTickets, &m.ClosedTickets, &m.AIHandledTickets)

	_ = s.crm.Pool.QueryRow(r.Context(), `
		SELECT count(*), count(*) FILTER (WHERE opt_out = true)
		FROM contacts WHERE tenant_id = $1::uuid`, p.Tenant.ID).
		Scan(&m.TotalContacts, &m.OptOutContacts)

	_ = s.crm.Pool.QueryRow(r.Context(), `
		SELECT count(*) FILTER (WHERE status = 'open'), count(*)
		FROM whatsapp_instances WHERE tenant_id = $1::uuid`, p.Tenant.ID).
		Scan(&m.ConnectedDevices, &m.TotalDevices)

	_ = s.crm.Pool.QueryRow(r.Context(), `
		SELECT count(*), coalesce(sum(value), 0)::float8
		FROM kanban_cards WHERE tenant_id = $1::uuid`, p.Tenant.ID).
		Scan(&m.KanbanCardsCount, &m.PipelineValue)

	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT q.id::text, q.name, q.color, count(t.id)::int
		FROM queues q
		LEFT JOIN tickets t ON t.queue_id = q.id AND t.tenant_id = q.tenant_id AND t.status != 'closed'
		WHERE q.tenant_id = $1::uuid
		GROUP BY q.id, q.name, q.color, q."order"
		ORDER BY q."order" ASC`, p.Tenant.ID)
	m.QueueDistribution = make([]crm.DashboardQueueStat, 0, 8)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var st crm.DashboardQueueStat
			if err := rows.Scan(&st.QueueID, &st.QueueName, &st.Color, &st.Count); err == nil {
				m.QueueDistribution = append(m.QueueDistribution, st)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"success": true, "metrics": m})
}

func (s *Server) handleListContacts(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, tenant_id::text, name, number, email, document, opt_out, tags, extra_info, created_at, updated_at
		FROM contacts
		WHERE tenant_id = $1::uuid
		  AND ($2 = '' OR name ILIKE $3 OR number ILIKE $3 OR coalesce(email, '') ILIKE $3 OR coalesce(document, '') ILIKE $3)
		ORDER BY updated_at DESC LIMIT 200`, p.Tenant.ID, search, "%"+search+"%")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar contatos")
		return
	}
	defer rows.Close()
	list := make([]crm.ContactItem, 0, 32)
	for rows.Next() {
		var c crm.ContactItem
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.Number, &c.Email, &c.Document, &c.OptOut, &c.Tags, &c.ExtraInfo, &c.CreatedAt, &c.UpdatedAt); err == nil {
			list = append(list, c)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "contacts": list})
}

func (s *Server) handleCreateContact(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name      string          `json:"name"`
		Number    string          `json:"number"`
		Email     *string         `json:"email"`
		Document  *string         `json:"document"`
		Tags      json.RawMessage `json:"tags"`
		ExtraInfo json.RawMessage `json:"extraInfo"`
	}
	if err := decodeJSONBody(w, r, 32<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Number) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome e número obrigatórios")
		return
	}
	tags := req.Tags
	if len(tags) == 0 {
		tags = json.RawMessage("[]")
	}
	extra := req.ExtraInfo
	if len(extra) == 0 {
		extra = json.RawMessage("{}")
	}
	var c crm.ContactItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO contacts (tenant_id, name, number, email, document, tags, extra_info)
		VALUES ($1::uuid, $2, $3, $4, $5, $6::jsonb, $7::jsonb)
		RETURNING id::text, tenant_id::text, name, number, email, document, opt_out, tags, extra_info, created_at, updated_at`,
		p.Tenant.ID, strings.TrimSpace(req.Name), strings.TrimSpace(req.Number), req.Email, req.Document, string(tags), string(extra)).
		Scan(&c.ID, &c.TenantID, &c.Name, &c.Number, &c.Email, &c.Document, &c.OptOut, &c.Tags, &c.ExtraInfo, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar contato")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "contact": c})
}

func (s *Server) handleUpdateContact(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Name      *string         `json:"name"`
		Number    *string         `json:"number"`
		Email     *string         `json:"email"`
		Document  *string         `json:"document"`
		OptOut    *bool           `json:"optOut"`
		Tags      json.RawMessage `json:"tags"`
		ExtraInfo json.RawMessage `json:"extraInfo"`
	}
	if err := decodeJSONBody(w, r, 32<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	var c crm.ContactItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		UPDATE contacts SET
			name = coalesce($1, name),
			number = coalesce($2, number),
			email = coalesce($3, email),
			document = coalesce($4, document),
			opt_out = coalesce($5, opt_out),
			tags = coalesce($6::jsonb, tags),
			extra_info = coalesce($7::jsonb, extra_info),
			updated_at = NOW()
		WHERE id = $8::uuid AND tenant_id = $9::uuid
		RETURNING id::text, tenant_id::text, name, number, email, document, opt_out, tags, extra_info, created_at, updated_at`,
		req.Name, req.Number, req.Email, req.Document, req.OptOut, nullableJSON(req.Tags), nullableJSON(req.ExtraInfo), id, p.Tenant.ID).
		Scan(&c.ID, &c.TenantID, &c.Name, &c.Number, &c.Email, &c.Document, &c.OptOut, &c.Tags, &c.ExtraInfo, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "contato não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "contact": c})
}

func (s *Server) handleDeleteContact(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM contacts WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "contato não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListInstances(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, tenant_id::text, name, instance_key, phone, status, qrcode, is_default, is_ai_enabled, last_connected_at, created_at, updated_at
		FROM whatsapp_instances WHERE tenant_id = $1::uuid ORDER BY created_at DESC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar instâncias")
		return
	}
	defer rows.Close()
	list := make([]crm.InstanceItem, 0, 8)
	for rows.Next() {
		var inst crm.InstanceItem
		if err := rows.Scan(&inst.ID, &inst.TenantID, &inst.Name, &inst.InstanceKey, &inst.Phone, &inst.Status, &inst.QRCode, &inst.IsDefault, &inst.IsAIEnabled, &inst.LastConnectedAt, &inst.CreatedAt, &inst.UpdatedAt); err == nil {
			list = append(list, inst)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "instances": list})
}

func (s *Server) handleCreateInstance(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name        string `json:"name"`
		IsAIEnabled bool   `json:"isAiEnabled"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome da instância obrigatório")
		return
	}
	rnd := make([]byte, 6)
	_, _ = rand.Read(rnd)
	instanceKey := "dm-" + hex.EncodeToString(rnd)
	token := hex.EncodeToString(rnd) + "-" + p.Tenant.ID[:8]

	qr, evoErr := s.crm.Evolution.CreateInstance(r.Context(), instanceKey, token)
	status := "connecting"
	if evoErr != nil {
		s.logger.Warn("falha ao provisionar instância na Evolution API", "erro", evoErr)
	}
	var qrPtr *string
	if qr != "" {
		qrPtr = &qr
	}
	var inst crm.InstanceItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO whatsapp_instances (tenant_id, name, instance_key, token, status, qrcode, is_ai_enabled)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, tenant_id::text, name, instance_key, phone, status, qrcode, is_default, is_ai_enabled, last_connected_at, created_at, updated_at`,
		p.Tenant.ID, strings.TrimSpace(req.Name), instanceKey, token, status, qrPtr, req.IsAIEnabled).
		Scan(&inst.ID, &inst.TenantID, &inst.Name, &inst.InstanceKey, &inst.Phone, &inst.Status, &inst.QRCode, &inst.IsDefault, &inst.IsAIEnabled, &inst.LastConnectedAt, &inst.CreatedAt, &inst.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao salvar instância")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "instance": inst})
}

func (s *Server) handleInstanceQRCode(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var instanceKey string
	var cachedQR *string
	var currentStatus string
	err := s.crm.Pool.QueryRow(r.Context(), `SELECT instance_key, qrcode, status FROM whatsapp_instances WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID).
		Scan(&instanceKey, &cachedQR, &currentStatus)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "instância não encontrada")
		return
	}
	qr, status, evoErr := s.crm.Evolution.FetchQRCode(r.Context(), instanceKey)
	if evoErr == nil && qr != "" {
		_, _ = s.crm.Pool.Exec(r.Context(), `UPDATE whatsapp_instances SET qrcode = $1, status = $2, updated_at = NOW() WHERE id = $3::uuid`, qr, status, id)
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "qrcode": qr, "status": status})
		return
	}
	outQR := ""
	if cachedQR != nil {
		outQR = *cachedQR
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "qrcode": outQR, "status": defaultString(status, currentStatus)})
}

func (s *Server) handleDeleteInstance(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var instanceKey string
	err := s.crm.Pool.QueryRow(r.Context(), `DELETE FROM whatsapp_instances WHERE id = $1::uuid AND tenant_id = $2::uuid RETURNING instance_key`, id, p.Tenant.ID).Scan(&instanceKey)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "instância não encontrada")
		return
	}
	if evoErr := s.crm.Evolution.DeleteInstance(r.Context(), instanceKey); evoErr != nil {
		s.logger.Warn("falha ao remover instância na Evolution API", "erro", evoErr)
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleCreateQueue(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name              string  `json:"name"`
		Color             string  `json:"color"`
		GreetingMessage   *string `json:"greetingMessage"`
		OutOfHoursMessage *string `json:"outOfHoursMessage"`
		Order             int     `json:"order"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome da fila obrigatório")
		return
	}
	color := defaultString(req.Color, "#3b82f6")
	var q crm.QueueItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO queues (tenant_id, name, color, greeting_message, out_of_hours_message, "order")
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		RETURNING id::text, tenant_id::text, name, color, greeting_message, out_of_hours_message, schedules, "order", created_at, updated_at`,
		p.Tenant.ID, strings.TrimSpace(req.Name), color, req.GreetingMessage, req.OutOfHoursMessage, req.Order).
		Scan(&q.ID, &q.TenantID, &q.Name, &q.Color, &q.GreetingMessage, &q.OutOfHoursMessage, &q.Schedules, &q.Order, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar fila")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "queue": q})
}

func (s *Server) handleUpdateQueue(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Name              *string `json:"name"`
		Color             *string `json:"color"`
		GreetingMessage   *string `json:"greetingMessage"`
		OutOfHoursMessage *string `json:"outOfHoursMessage"`
		Order             *int    `json:"order"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	var q crm.QueueItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		UPDATE queues SET
			name = coalesce($1, name),
			color = coalesce($2, color),
			greeting_message = coalesce($3, greeting_message),
			out_of_hours_message = coalesce($4, out_of_hours_message),
			"order" = coalesce($5, "order"),
			updated_at = NOW()
		WHERE id = $6::uuid AND tenant_id = $7::uuid
		RETURNING id::text, tenant_id::text, name, color, greeting_message, out_of_hours_message, schedules, "order", created_at, updated_at`,
		req.Name, req.Color, req.GreetingMessage, req.OutOfHoursMessage, req.Order, id, p.Tenant.ID).
		Scan(&q.ID, &q.TenantID, &q.Name, &q.Color, &q.GreetingMessage, &q.OutOfHoursMessage, &q.Schedules, &q.Order, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "fila não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "queue": q})
}

func (s *Server) handleDeleteQueue(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM queues WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "fila não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleCreateQuickReply(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Shortcut string `json:"shortcut"`
		Title    string `json:"title"`
		Message  string `json:"message"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Shortcut) == "" || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Message) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "atalho, título e mensagem obrigatórios")
		return
	}
	shortcut := strings.TrimSpace(req.Shortcut)
	if !strings.HasPrefix(shortcut, "/") {
		shortcut = "/" + shortcut
	}
	var item crm.QuickReplyItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO quick_replies (tenant_id, shortcut, title, message)
		VALUES ($1::uuid, $2, $3, $4)
		RETURNING id::text, tenant_id::text, shortcut, title, message, created_at, updated_at`,
		p.Tenant.ID, shortcut, strings.TrimSpace(req.Title), strings.TrimSpace(req.Message)).
		Scan(&item.ID, &item.TenantID, &item.Shortcut, &item.Title, &item.Message, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar resposta rápida")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "quickReply": item})
}

func (s *Server) handleUpdateQuickReply(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Shortcut *string `json:"shortcut"`
		Title    *string `json:"title"`
		Message  *string `json:"message"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	var item crm.QuickReplyItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		UPDATE quick_replies SET
			shortcut = coalesce($1, shortcut),
			title = coalesce($2, title),
			message = coalesce($3, message),
			updated_at = NOW()
		WHERE id = $4::uuid AND tenant_id = $5::uuid
		RETURNING id::text, tenant_id::text, shortcut, title, message, created_at, updated_at`,
		req.Shortcut, req.Title, req.Message, id, p.Tenant.ID).
		Scan(&item.ID, &item.TenantID, &item.Shortcut, &item.Title, &item.Message, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "resposta rápida não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "quickReply": item})
}

func (s *Server) handleDeleteQuickReply(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM quick_replies WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resposta rápida não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleUpdateKanbanCard(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Title  *string `json:"title"`
		Value  *string `json:"value"`
		LaneID *string `json:"laneId"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `
		UPDATE kanban_cards SET
			title = coalesce($1, title),
			value = coalesce($2::numeric, value),
			lane_id = coalesce($3::uuid, lane_id),
			updated_at = NOW()
		WHERE id = $4::uuid AND tenant_id = $5::uuid`,
		req.Title, req.Value, req.LaneID, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "card não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleDeleteKanbanCard(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM kanban_cards WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "card não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleCreateFlow(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		TriggerType string  `json:"triggerType"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "nome do fluxo obrigatório")
		return
	}
	trig := defaultString(req.TriggerType, "keyword")
	defaultNodes := `[{"id":"node-start","type":"start","position":{"x":80,"y":120},"data":{"label":"Início","text":"Gatilho de entrada"}}]`
	var f crm.FlowItem
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO flows (tenant_id, name, description, trigger_type, trigger_keywords, nodes, edges, active)
		VALUES ($1::uuid, $2, $3, $4, '[]'::jsonb, $5::jsonb, '[]'::jsonb, true)
		RETURNING id::text, tenant_id::text, name, description, trigger_type, trigger_keywords, nodes, edges, active, created_at, updated_at`,
		p.Tenant.ID, strings.TrimSpace(req.Name), req.Description, trig, defaultNodes).
		Scan(&f.ID, &f.TenantID, &f.Name, &f.Description, &f.TriggerType, &f.TriggerKeywords, &f.Nodes, &f.Edges, &f.Active, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar fluxo")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "flow": f})
}

func (s *Server) handleDeleteFlow(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM flows WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "fluxo não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleUpdateKnowledge(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Title    *string `json:"title"`
		Category *string `json:"category"`
		Content  *string `json:"content"`
		IsActive *bool   `json:"isActive"`
	}
	if err := decodeJSONBody(w, r, 64<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `
		UPDATE knowledge_documents SET
			title = coalesce($1, title),
			category = coalesce($2, category),
			content = coalesce($3, content),
			is_active = coalesce($4, is_active),
			updated_at = NOW()
		WHERE id = $5::uuid AND tenant_id = $6::uuid`,
		req.Title, req.Category, req.Content, req.IsActive, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "documento não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleDeleteKnowledge(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM knowledge_documents WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "documento não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleListCampaigns(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, whatsapp_id::text, name, message_template, status, total_contacts, sent_contacts, failed_contacts, created_at
		FROM campaigns WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar campanhas")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 16)
	for rows.Next() {
		var id, waID, name, tpl, status string
		var total, sent, failed int
		var createdAt any
		if err := rows.Scan(&id, &waID, &name, &tpl, &status, &total, &sent, &failed, &createdAt); err == nil {
			list = append(list, map[string]any{
				"id":              id,
				"whatsappId":      waID,
				"name":            name,
				"messageTemplate": tpl,
				"status":          status,
				"totalContacts":   total,
				"sentContacts":    sent,
				"failedContacts":  failed,
				"createdAt":       createdAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "campaigns": list})
}

func (s *Server) handleCreateCampaign(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		WhatsappID      string `json:"whatsappId"`
		Name            string `json:"name"`
		MessageTemplate string `json:"messageTemplate"`
	}
	if err := decodeJSONBody(w, r, 32<<10, &req, false); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.MessageTemplate) == "" || strings.TrimSpace(req.WhatsappID) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "instância, nome e mensagem obrigatórios")
		return
	}
	var totalContacts int
	_ = s.crm.Pool.QueryRow(r.Context(), `SELECT count(*) FROM contacts WHERE tenant_id = $1::uuid AND opt_out = false`, p.Tenant.ID).Scan(&totalContacts)
	var id string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO campaigns (tenant_id, whatsapp_id, name, message_template, status, total_contacts)
		VALUES ($1::uuid, $2::uuid, $3, $4, 'draft', $5)
		RETURNING id::text`,
		p.Tenant.ID, req.WhatsappID, strings.TrimSpace(req.Name), strings.TrimSpace(req.MessageTemplate), totalContacts).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar campanha")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "id": id})
}

func (s *Server) handleDeleteCampaign(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.crm.Pool.Exec(r.Context(), `DELETE FROM campaigns WHERE id = $1::uuid AND tenant_id = $2::uuid`, id, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "campanha não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}
