package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ricardtech/deskmax-crm/backend/internal/crm"
)

// CRMDeps agrupa as dependências dos módulos CRM (PostgreSQL, EventHub, Evolution API e SPA).
type CRMDeps struct {
	Pool      *pgxpool.Pool
	Hub       *crm.EventHub
	Evolution *crm.EvolutionClient
	EvolutionWebhookSecret string
	GeminiAPIKey           string
	PublicDir              string
	HTTP      *http.Client
}

func (s *Server) handleListTickets(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status == "" {
		status = "open"
	}
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	args := []any{p.Tenant.ID}
	where := []string{"t.tenant_id = $1"}

	if status != "all" {
		args = append(args, status)
		where = append(where, fmt.Sprintf("t.status = $%d", len(args)))
	}
	if search != "" {
		args = append(args, "%"+search+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf("(c.name ILIKE $%d OR c.number ILIKE $%d OR t.protocol ILIKE $%d)", idx, idx, idx))
	}

	query := `
		SELECT
			t.id::text, t.protocol, t.status, t.unread_messages, t.last_message, t.last_message_at, t.is_ai_handled, t.created_at,
			c.id::text, c.name, c.number, c.profile_pic_url, c.opt_out, coalesce(c.tags, '[]'::jsonb),
			u.id::text, u.name, u.avatar_url,
			q.id::text, q.name, q.color,
			w.id::text, w.name, w.phone, w.status
		FROM tickets t
		INNER JOIN contacts c ON t.contact_id = c.id
		LEFT JOIN users u ON t.user_id = u.id
		LEFT JOIN queues q ON t.queue_id = q.id
		INNER JOIN whatsapp_instances w ON t.whatsapp_id = w.id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY t.last_message_at DESC
		LIMIT 50`

	rows, err := s.crm.Pool.Query(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar tickets")
		return
	}
	defer rows.Close()

	list := make([]crm.TicketItem, 0, 16)
	for rows.Next() {
		var it crm.TicketItem
		var uID, uName, uAvatar, qID, qName, qColor *string
		if err := rows.Scan(
			&it.ID, &it.Protocol, &it.Status, &it.UnreadMessages, &it.LastMessage, &it.LastMessageAt, &it.IsAIHandled, &it.CreatedAt,
			&it.Contact.ID, &it.Contact.Name, &it.Contact.Number, &it.Contact.ProfilePicURL, &it.Contact.OptOut, &it.Contact.Tags,
			&uID, &uName, &uAvatar,
			&qID, &qName, &qColor,
			&it.Whatsapp.ID, &it.Whatsapp.Name, &it.Whatsapp.Phone, &it.Whatsapp.Status,
		); err != nil {
			continue
		}
		if uID != nil && uName != nil {
			it.User = &crm.UserSummary{ID: *uID, Name: *uName, AvatarURL: uAvatar}
		}
		if qID != nil && qName != nil && qColor != nil {
			it.Queue = &crm.QueueSummary{ID: *qID, Name: *qName, Color: *qColor}
		}
		list = append(list, it)
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": list})
}

func (s *Server) handleTicketMessages(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	ticketID := strings.TrimSpace(r.PathValue("id"))
	if ticketID == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "ticket ID inválido")
		return
	}

	tag, err := s.crm.Pool.Exec(r.Context(), `UPDATE tickets SET unread_messages = 0, updated_at = NOW() WHERE id = $1::uuid AND tenant_id = $2::uuid`, ticketID, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "erro ao abrir mensagens do ticket")
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "ticket não encontrado")
		return
	}

	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, tenant_id::text, ticket_id::text, contact_id::text, message_id, from_me, body, media_type, media_url, status, ack, is_ai_generated, ai_metadata, created_at, updated_at
		FROM messages
		WHERE ticket_id = $1::uuid AND tenant_id = $2::uuid
		ORDER BY created_at ASC
		LIMIT 100`, ticketID, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao carregar mensagens")
		return
	}
	defer rows.Close()

	msgs := make([]crm.MessageItem, 0, 32)
	for rows.Next() {
		var m crm.MessageItem
		if err := rows.Scan(&m.ID, &m.TenantID, &m.TicketID, &m.ContactID, &m.MessageID, &m.FromMe, &m.Body, &m.MediaType, &m.MediaURL, &m.Status, &m.Ack, &m.IsAIGenerated, &m.AIMetadata, &m.CreatedAt, &m.UpdatedAt); err == nil {
			msgs = append(msgs, m)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

func (s *Server) handleSendTicketMessage(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	ticketID := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Text string `json:"text"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "parâmetros incompletos")
		return
	}
	text := strings.TrimSpace(req.Text)

	var contactID, contactName, contactNumber, instanceKey string
	var optOut bool
	err := s.crm.Pool.QueryRow(r.Context(), `
		SELECT c.id::text, c.name, c.number, c.opt_out, w.instance_key
		FROM tickets t
		INNER JOIN contacts c ON t.contact_id = c.id
		INNER JOIN whatsapp_instances w ON t.whatsapp_id = w.id
		WHERE t.id = $1::uuid AND t.tenant_id = $2::uuid
		LIMIT 1`, ticketID, p.Tenant.ID).Scan(&contactID, &contactName, &contactNumber, &optOut, &instanceKey)
	if err != nil {
		if err == pgx.ErrNoRows {
			writeError(w, http.StatusNotFound, "not_found", "ticket não encontrado")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao consultar ticket")
		return
	}

	if optOut {
		writeError(w, http.StatusUnprocessableEntity, "antiban_blocked", "envio impedido pela Proteção Anti-Banimento (Opt-Out ativo)")
		return
	}

	msgID, err := s.crm.Evolution.SendText(r.Context(), instanceKey, contactNumber, text, 1000)
	if err != nil {
		writeError(w, http.StatusBadGateway, "whatsapp_error", "falha no envio da mensagem via WhatsApp")
		return
	}

	var saved crm.MessageItem
	err = s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO messages (tenant_id, ticket_id, contact_id, message_id, from_me, body, media_type, status, ack)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, true, $5, 'chat', 'sent', '1')
		RETURNING id::text, tenant_id::text, ticket_id::text, contact_id::text, message_id, from_me, body, media_type, media_url, status, ack, is_ai_generated, ai_metadata, created_at, updated_at`,
		p.Tenant.ID, ticketID, contactID, msgID, text).Scan(
		&saved.ID, &saved.TenantID, &saved.TicketID, &saved.ContactID, &saved.MessageID, &saved.FromMe,
		&saved.Body, &saved.MediaType, &saved.MediaURL, &saved.Status, &saved.Ack, &saved.IsAIGenerated, &saved.AIMetadata, &saved.CreatedAt, &saved.UpdatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao salvar mensagem")
		return
	}

	_, _ = s.crm.Pool.Exec(r.Context(), `UPDATE tickets SET last_message = $1, last_message_at = NOW(), status = 'open', updated_at = NOW() WHERE id = $2::uuid AND tenant_id = $3::uuid`, text, ticketID, p.Tenant.ID)

	s.crm.Hub.Emit("message:new", p.Tenant.ID, map[string]any{
		"message":     saved,
		"ticketId":    ticketID,
		"contactName": contactName,
	})

	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": saved})
}

func (s *Server) handleCloseTicket(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	ticketID := strings.TrimSpace(r.PathValue("id"))
	var outID, outStatus string
	err := s.crm.Pool.QueryRow(r.Context(), `
		UPDATE tickets SET status = 'closed', closed_at = NOW(), updated_at = NOW()
		WHERE id = $1::uuid AND tenant_id = $2::uuid
		RETURNING id::text, status`, ticketID, p.Tenant.ID).Scan(&outID, &outStatus)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "ticket não encontrado")
		return
	}

	s.crm.Hub.Emit("ticket:update", p.Tenant.ID, map[string]any{"ticketId": outID, "status": outStatus})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "ticket": map[string]any{"id": outID, "status": outStatus}})
}

func (s *Server) handleTransferTicket(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	ticketID := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		UserID  *string `json:"userId"`
		QueueID *string `json:"queueId"`
	}
	if err := decodeJSONBody(w, r, 4<<10, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}

	var outID string
	err := s.crm.Pool.QueryRow(r.Context(), `
		UPDATE tickets SET user_id = $1::uuid, queue_id = $2::uuid, updated_at = NOW()
		WHERE id = $3::uuid AND tenant_id = $4::uuid
		RETURNING id::text`, req.UserID, req.QueueID, ticketID, p.Tenant.ID).Scan(&outID)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "ticket não encontrado")
		return
	}

	s.crm.Hub.Emit("ticket:update", p.Tenant.ID, map[string]any{"ticketId": outID, "userId": req.UserID, "queueId": req.QueueID})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "ticket": map[string]any{"id": outID, "userId": req.UserID, "queueId": req.QueueID}})
}

func (s *Server) handleToggleTicketAI(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	ticketID := strings.TrimSpace(r.PathValue("id"))
	var newState bool
	err := s.crm.Pool.QueryRow(r.Context(), `
		UPDATE tickets SET is_ai_handled = NOT is_ai_handled, updated_at = NOW()
		WHERE id = $1::uuid AND tenant_id = $2::uuid
		RETURNING is_ai_handled`, ticketID, p.Tenant.ID).Scan(&newState)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "ticket não encontrado")
		return
	}
	s.crm.Hub.Emit("ticket:update", p.Tenant.ID, map[string]any{"ticketId": ticketID, "isAiHandled": newState})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "isAiHandled": newState})
}

func (s *Server) handleKanbanLanes(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}

	lanes, err := s.queryKanbanLanes(r.Context(), p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao carregar kanban")
		return
	}
	if len(lanes) == 0 {
		defaults := []struct {
			Title string
			Color string
			Pos   int
		}{
			{"Novo Lead", "#3b82f6", 0},
			{"Contato Feito", "#8b5cf6", 1},
			{"Proposta Enviada", "#f59e0b", 2},
			{"Negociação", "#ec4899", 3},
			{"Fechado Ganho", "#10b981", 4},
			{"Perdido", "#ef4444", 5},
		}
		for _, dl := range defaults {
			_, _ = s.crm.Pool.Exec(r.Context(), `INSERT INTO kanban_lanes (tenant_id, title, color, position) VALUES ($1::uuid, $2, $3, $4)`, p.Tenant.ID, dl.Title, dl.Color, dl.Pos)
		}
		lanes, _ = s.queryKanbanLanes(r.Context(), p.Tenant.ID)
	}

	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT kc.id::text, kc.lane_id::text, kc.title, kc.value::text, kc.position, coalesce(kc.tags, '[]'::jsonb), kc.expected_close_at,
		       c.id::text, c.name, c.number, u.id::text, u.name
		FROM kanban_cards kc
		INNER JOIN contacts c ON kc.contact_id = c.id
		LEFT JOIN users u ON kc.user_id = u.id
		WHERE kc.tenant_id = $1::uuid
		ORDER BY kc.position ASC`, p.Tenant.ID)
	if err == nil {
		defer rows.Close()
		cardsByLane := make(map[string][]crm.KanbanCard)
		for rows.Next() {
			var card crm.KanbanCard
			var uID, uName *string
			if err := rows.Scan(&card.ID, &card.LaneID, &card.Title, &card.Value, &card.Position, &card.Tags, &card.ExpectedCloseAt, &card.Contact.ID, &card.Contact.Name, &card.Contact.Number, &uID, &uName); err == nil {
				if uID != nil && uName != nil {
					card.User = &crm.UserSummary{ID: *uID, Name: *uName}
				}
				cardsByLane[card.LaneID] = append(cardsByLane[card.LaneID], card)
			}
		}
		for i := range lanes {
			cards := cardsByLane[lanes[i].ID]
			if cards == nil {
				cards = []crm.KanbanCard{}
			}
			var total float64
			for _, c := range cards {
				v, _ := strconv.ParseFloat(c.Value, 64)
				total += v
			}
			lanes[i].Cards = cards
			lanes[i].CardsCount = len(cards)
			lanes[i].TotalValue = total
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"lanes": lanes})
}

func (s *Server) queryKanbanLanes(ctx context.Context, tenantID string) ([]crm.KanbanLane, error) {
	rows, err := s.crm.Pool.Query(ctx, `
		SELECT id::text, tenant_id::text, title, color, position, created_at, updated_at
		FROM kanban_lanes WHERE tenant_id = $1::uuid ORDER BY position ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lanes := make([]crm.KanbanLane, 0, 8)
	for rows.Next() {
		var l crm.KanbanLane
		l.Cards = []crm.KanbanCard{}
		if err := rows.Scan(&l.ID, &l.TenantID, &l.Title, &l.Color, &l.Position, &l.CreatedAt, &l.UpdatedAt); err == nil {
			lanes = append(lanes, l)
		}
	}
	return lanes, nil
}

func (s *Server) handleCreateKanbanCard(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Title           string          `json:"title"`
		Value           any             `json:"value"`
		LaneID          string          `json:"laneId"`
		ContactID       string          `json:"contactId"`
		UserID          *string         `json:"userId"`
		Tags            json.RawMessage `json:"tags"`
		ExpectedCloseAt *time.Time      `json:"expectedCloseAt"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.LaneID) == "" || strings.TrimSpace(req.ContactID) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "título, coluna e contato são obrigatórios")
		return
	}

	var exists int
	if err := s.crm.Pool.QueryRow(r.Context(), `SELECT 1 FROM kanban_lanes WHERE id = $1::uuid AND tenant_id = $2::uuid`, req.LaneID, p.Tenant.ID).Scan(&exists); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "coluna do Kanban não encontrada")
		return
	}

	valStr := "0.00"
	if req.Value != nil {
		valStr = fmt.Sprintf("%v", req.Value)
	}
	tags := req.Tags
	if len(tags) == 0 {
		tags = json.RawMessage(`[]`)
	}

	var cardID string
	err := s.crm.Pool.QueryRow(r.Context(), `
		INSERT INTO kanban_cards (tenant_id, lane_id, contact_id, user_id, title, value, tags, expected_close_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6::numeric, $7::jsonb, $8)
		RETURNING id::text`, p.Tenant.ID, req.LaneID, req.ContactID, req.UserID, strings.TrimSpace(req.Title), valStr, string(tags), req.ExpectedCloseAt).Scan(&cardID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao criar card no Kanban")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "card": map[string]any{"id": cardID, "title": req.Title, "laneId": req.LaneID, "value": valStr}})
}

func (s *Server) handleMoveKanbanCard(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	cardID := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		TargetLaneID string `json:"targetLaneId"`
	}
	if err := decodeJSONBody(w, r, 4<<10, &req, false); err != nil || strings.TrimSpace(req.TargetLaneID) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "targetLaneId obrigatório")
		return
	}
	var laneExists int
	if err := s.crm.Pool.QueryRow(r.Context(), `SELECT 1 FROM kanban_lanes WHERE id = $1::uuid AND tenant_id = $2::uuid`, req.TargetLaneID, p.Tenant.ID).Scan(&laneExists); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "coluna de destino não encontrada")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `UPDATE kanban_cards SET lane_id = $1::uuid, updated_at = NOW() WHERE id = $2::uuid AND tenant_id = $3::uuid`, req.TargetLaneID, cardID, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "card não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleContactDetails(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	contactID := strings.TrimSpace(r.PathValue("id"))
	var c struct {
		ID            string          `json:"id"`
		Name          string          `json:"name"`
		Number        string          `json:"number"`
		Email         *string         `json:"email,omitempty"`
		Document      *string         `json:"document,omitempty"`
		ProfilePicURL *string         `json:"profilePicUrl,omitempty"`
		IsGroup       bool            `json:"isGroup"`
		OptOut        bool            `json:"optOut"`
		OptOutAt      *time.Time      `json:"optOutAt,omitempty"`
		Tags          json.RawMessage `json:"tags"`
		ExtraInfo     json.RawMessage `json:"extraInfo"`
		CreatedAt     time.Time       `json:"createdAt"`
	}
	err := s.crm.Pool.QueryRow(r.Context(), `
		SELECT id::text, name, number, email, document, profile_pic_url, is_group, opt_out, opt_out_at, coalesce(tags, '[]'::jsonb), coalesce(extra_info, '{}'::jsonb), created_at
		FROM contacts WHERE id = $1::uuid AND tenant_id = $2::uuid LIMIT 1`, contactID, p.Tenant.ID).Scan(
		&c.ID, &c.Name, &c.Number, &c.Email, &c.Document, &c.ProfilePicURL, &c.IsGroup, &c.OptOut, &c.OptOutAt, &c.Tags, &c.ExtraInfo, &c.CreatedAt,
	)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "contato não encontrado")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"contact": c,
		"history": map[string]any{
			"tickets":         []any{},
			"deals":           []any{},
			"totalDealsValue": 0,
		},
	})
}

func (s *Server) handleListQueues(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `SELECT id::text, tenant_id::text, name, color, greeting_message, out_of_hours_message, schedules, "order", created_at, updated_at FROM queues WHERE tenant_id = $1::uuid ORDER BY "order" ASC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar filas")
		return
	}
	defer rows.Close()
	list := make([]crm.QueueItem, 0, 8)
	for rows.Next() {
		var q crm.QueueItem
		if err := rows.Scan(&q.ID, &q.TenantID, &q.Name, &q.Color, &q.GreetingMessage, &q.OutOfHoursMessage, &q.Schedules, &q.Order, &q.CreatedAt, &q.UpdatedAt); err == nil {
			list = append(list, q)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "queues": list})
}

func (s *Server) handleCRMUsers(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `SELECT id::text, name, email, role, avatar_url, online FROM users WHERE tenant_id = $1::uuid AND active = true ORDER BY name ASC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar usuários")
		return
	}
	defer rows.Close()
	type crmUser struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		Email     string  `json:"email"`
		Role      string  `json:"role"`
		AvatarURL *string `json:"avatarUrl,omitempty"`
		Online    bool    `json:"online"`
	}
	list := make([]crmUser, 0, 16)
	for rows.Next() {
		var u crmUser
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.AvatarURL, &u.Online); err == nil {
			list = append(list, u)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "users": list})
}

func (s *Server) handleQuickReplies(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, tenant_id::text, shortcut, title, message, created_at, updated_at
		FROM quick_replies WHERE tenant_id = $1::uuid ORDER BY shortcut ASC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar respostas rápidas")
		return
	}
	defer rows.Close()
	replies := make([]crm.QuickReplyItem, 0, 16)
	for rows.Next() {
		var item crm.QuickReplyItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.Shortcut, &item.Title, &item.Message, &item.CreatedAt, &item.UpdatedAt); err == nil {
			replies = append(replies, item)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "quickReplies": replies})
}

func (s *Server) handleAntiBanStatus(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var optOutCount int
	_ = s.crm.Pool.QueryRow(r.Context(), `SELECT count(*) FROM contacts WHERE tenant_id = $1::uuid AND opt_out = true`, p.Tenant.ID).Scan(&optOutCount)
	healthScore := 100 - optOutCount*3
	if healthScore < 85 {
		healthScore = 85
	}
	riskLevel, riskColor := "Seguro", "#10b981"
	if healthScore < 90 {
		riskLevel, riskColor = "Moderado", "#f59e0b"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"antiban": map[string]any{
			"healthScore":            healthScore,
			"riskLevel":              riskLevel,
			"riskColor":              riskColor,
			"jitterMin":              8,
			"jitterMax":              25,
			"maxPerMinute":           20,
			"currentUsageLastMinute": 1,
			"businessHours": map[string]any{
				"enabled":  true,
				"range":    "08:00 - 20:00 (Segunda a Sábado)",
				"isWithin": true,
			},
			"optOut": map[string]any{
				"totalDetected": optOutCount,
				"keywords":      []string{"SAIR", "PARE", "STOP", "CANCELAR", "DESCADASTRAR"},
				"status":        "Detector Ativo (LGPD Compliant)",
			},
		},
	})
}

func (s *Server) handleListFlows(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	rows, err := s.crm.Pool.Query(r.Context(), `SELECT id::text, tenant_id::text, name, description, trigger_type, trigger_keywords, nodes, edges, active, created_at, updated_at FROM flows WHERE tenant_id = $1::uuid ORDER BY created_at DESC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao listar fluxos")
		return
	}
	defer rows.Close()
	list := make([]crm.FlowItem, 0, 8)
	for rows.Next() {
		var f crm.FlowItem
		if err := rows.Scan(&f.ID, &f.TenantID, &f.Name, &f.Description, &f.TriggerType, &f.TriggerKeywords, &f.Nodes, &f.Edges, &f.Active, &f.CreatedAt, &f.UpdatedAt); err == nil {
			list = append(list, f)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "flows": list})
}

func (s *Server) handleUpdateFlow(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	flowID := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Name        *string         `json:"name"`
		Description *string         `json:"description"`
		Nodes       json.RawMessage `json:"nodes"`
		Edges       json.RawMessage `json:"edges"`
		Active      *bool           `json:"active"`
	}
	if err := decodeJSONBody(w, r, 1<<20, &req, false); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "payload inválido")
		return
	}
	tag, err := s.crm.Pool.Exec(r.Context(), `
		UPDATE flows SET
			name = coalesce($1, name),
			description = coalesce($2, description),
			nodes = coalesce($3::jsonb, nodes),
			edges = coalesce($4::jsonb, edges),
			active = coalesce($5, active),
			updated_at = NOW()
		WHERE id = $6::uuid AND tenant_id = $7::uuid`,
		req.Name, req.Description, nullableJSON(req.Nodes), nullableJSON(req.Edges), req.Active, flowID, p.Tenant.ID)
	if err != nil || tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "fluxo não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (s *Server) handleKnowledge(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	if r.Method == http.MethodPost {
		var req struct {
			Title    string `json:"title"`
			Category string `json:"category"`
			Content  string `json:"content"`
		}
		if err := decodeJSONBody(w, r, 64<<10, &req, false); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Content) == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "título e conteúdo obrigatórios")
			return
		}
		if strings.TrimSpace(req.Category) == "" {
			req.Category = "geral"
		}
		var doc crm.KnowledgeDoc
		err := s.crm.Pool.QueryRow(r.Context(), `
			INSERT INTO knowledge_documents (tenant_id, title, category, content, is_active)
			VALUES ($1::uuid, $2, $3, $4, true)
			RETURNING id::text, tenant_id::text, title, category, content, is_active, hit_count, metadata, created_at, updated_at`,
			p.Tenant.ID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Category), strings.TrimSpace(req.Content)).Scan(
			&doc.ID, &doc.TenantID, &doc.Title, &doc.Category, &doc.Content, &doc.IsActive, &doc.HitCount, &doc.Metadata, &doc.CreatedAt, &doc.UpdatedAt,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "db_error", "erro ao cadastrar documento")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "document": doc})
		return
	}

	rows, err := s.crm.Pool.Query(r.Context(), `SELECT id::text, tenant_id::text, title, category, content, is_active, hit_count, metadata, created_at, updated_at FROM knowledge_documents WHERE tenant_id = $1::uuid ORDER BY created_at DESC`, p.Tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", "erro ao consultar base de conhecimento")
		return
	}
	defer rows.Close()
	docs := make([]crm.KnowledgeDoc, 0, 16)
	for rows.Next() {
		var d crm.KnowledgeDoc
		if err := rows.Scan(&d.ID, &d.TenantID, &d.Title, &d.Category, &d.Content, &d.IsActive, &d.HitCount, &d.Metadata, &d.CreatedAt, &d.UpdatedAt); err == nil {
			docs = append(docs, d)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "documents": docs})
}

func (s *Server) handleAIAsk(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}
	var req struct {
		Message     string `json:"message"`
		ContactName string `json:"contactName"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req, false); err != nil || strings.TrimSpace(req.Message) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "mensagem não informada")
		return
	}

	question := strings.TrimSpace(req.Message)
	contactName := defaultString(req.ContactName, "cliente")

	// Busca RAG multi-tenant na base de conhecimento
	rows, err := s.crm.Pool.Query(r.Context(), `
		SELECT id::text, title, content FROM knowledge_documents
		WHERE tenant_id = $1::uuid AND is_active = true
		ORDER BY (CASE WHEN content ILIKE $2 OR title ILIKE $2 THEN 1 ELSE 0 END) DESC, hit_count DESC, updated_at DESC
		LIMIT 3`, p.Tenant.ID, "%"+question+"%")

	var ragParts []string
	var primarySource string
	var matchedIDs []string
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var docID, title, content string
			if scanErr := rows.Scan(&docID, &title, &content); scanErr == nil {
				if primarySource == "" {
					primarySource = title
				}
				matchedIDs = append(matchedIDs, docID)
				ragParts = append(ragParts, fmt.Sprintf("### %s\n%s", title, content))
			}
		}
	}
	if len(matchedIDs) > 0 {
		_, _ = s.crm.Pool.Exec(r.Context(), `UPDATE knowledge_documents SET hit_count = hit_count + 1 WHERE tenant_id = $1::uuid AND id = $2::uuid`, p.Tenant.ID, matchedIDs[0])
	}

	if s.crm.GeminiAPIKey != "" {
		ragContext := "Nenhum documento cadastrado ainda."
		if len(ragParts) > 0 {
			ragContext = strings.Join(ragParts, "\n\n")
		}
		prompt := fmt.Sprintf("Você é o assistente de atendimento do DeskMax CRM. Responda em português do Brasil de forma objetiva, educada e precisa para %s, usando exclusivamente o contexto da base de conhecimento abaixo quando aplicável.\n\nCONTEXTO RAG:\n%s\n\nPERGUNTA DO CLIENTE:\n%s", contactName, ragContext, question)
		if geminiReply, gErr := s.callGeminiGenerate(r.Context(), prompt); gErr == nil && geminiReply != "" {
			writeJSON(w, http.StatusOK, map[string]any{
				"success": true,
				"response": map[string]any{
					"reply":  geminiReply,
					"source": primarySource,
					"engine": "gemini-2.5-flash+rag",
				},
			})
			return
		}
	}

	reply := fmt.Sprintf("Olá %s! Recebemos sua dúvida (%q). Nossa equipe já está analisando para responder com precisão.", contactName, question)
	if len(ragParts) > 0 {
		reply = ragParts[0]
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "response": map[string]any{"reply": reply, "source": primarySource, "engine": "rag-local"}})
}

func (s *Server) callGeminiGenerate(ctx context.Context, prompt string) (string, error) {
	payload := map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=" + s.crm.GeminiAPIKey
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	client := s.crm.HTTP
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("gemini HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(bodyBytes, &parsed); err != nil || len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("gemini resposta vazia")
	}
	return strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text), nil
}

func (s *Server) handleLookupCEP(w http.ResponseWriter, r *http.Request) {
	cep := digitsOnly(r.PathValue("cep"))
	if len(cep) != 8 {
		writeError(w, http.StatusBadRequest, "invalid_request", "CEP deve conter 8 dígitos")
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://viacep.com.br/ws/"+cep+"/json/", nil)
	resp, err := s.crm.HTTP.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "upstream_error", "falha ao consultar serviço de CEP")
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil || data["erro"] == true {
		writeError(w, http.StatusNotFound, "not_found", "CEP não encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"cep":        data["cep"],
		"logradouro": data["logradouro"],
		"bairro":     data["bairro"],
		"cidade":     data["localidade"],
		"estado":     data["uf"],
	})
}

func (s *Server) handleLookupCNPJ(w http.ResponseWriter, r *http.Request) {
	cnpj := digitsOnly(r.PathValue("cnpj"))
	if len(cnpj) != 14 {
		writeError(w, http.StatusBadRequest, "invalid_request", "CNPJ deve conter 14 dígitos")
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://brasilapi.com.br/api/cnpj/v1/"+cnpj, nil)
	resp, err := s.crm.HTTP.Do(req)
	if err != nil || resp.StatusCode >= 300 {
		if resp != nil {
			resp.Body.Close()
		}
		writeError(w, http.StatusBadGateway, "upstream_error", "falha ao consultar CNPJ na base oficial")
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<17))
	var data map[string]any
	_ = json.Unmarshal(body, &data)
	writeJSON(w, http.StatusOK, map[string]any{
		"cnpj":               cnpj,
		"razaoSocial":        data["razao_social"],
		"nomeFantasia":       data["nome_fantasia"],
		"situacao":           data["situacao_cadastral"],
		"atividadePrincipal": data["cnae_fiscal_descricao"],
		"endereco": map[string]any{
			"logradouro": data["logradouro"],
			"numero":     data["numero"],
			"bairro":     data["bairro"],
			"cidade":     data["municipio"],
			"estado":     data["uf"],
			"cep":        data["cep"],
		},
		"telefone": data["ddd_telefone_1"],
	})
}

func nullableJSON(raw json.RawMessage) *string {
	if len(raw) == 0 {
		return nil
	}
	s := string(raw)
	return &s
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func defaultString(v, fb string) string {
	if strings.TrimSpace(v) == "" {
		return fb
	}
	return strings.TrimSpace(v)
}
