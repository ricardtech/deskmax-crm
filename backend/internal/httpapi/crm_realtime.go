package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ricardtech/deskmax-crm/backend/internal/crm"
)

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	p, ok := principalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "não autenticado")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "sse_unsupported", "streaming SSE não suportado")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsubscribe := s.crm.Hub.Subscribe(p.Tenant.ID)
	defer unsubscribe()

	connected, _ := json.Marshal(map[string]any{
		"type":      "connected",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
	_, _ = fmt.Fprintf(w, "data: %s\n\n", connected)
	flusher.Flush()

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case evt, open := <-ch:
			if !open {
				return
			}
			raw, err := json.Marshal(evt)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
			flusher.Flush()
		case <-heartbeat.C:
			_, _ = fmt.Fprint(w, ": heartbeat\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) handleEvolutionWebhook(w http.ResponseWriter, r *http.Request) {
	if secret := strings.TrimSpace(s.crm.EvolutionWebhookSecret); secret != "" {
		provided := strings.TrimSpace(r.Header.Get("X-Webhook-Secret"))
		if provided == "" {
			if authHdr := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(authHdr), "bearer ") {
				provided = strings.TrimSpace(authHdr[7:])
			}
		}
		if provided == "" {
			provided = strings.TrimSpace(r.URL.Query().Get("secret"))
		}
		if len(provided) != len(secret) || subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) != 1 {
			writeError(w, http.StatusUnauthorized, "invalid_webhook_secret", "assinatura do webhook inválida")
			return
		}
	}
	var body struct {
		Event    string          `json:"event"`
		Instance string          `json:"instance"`
		Data     json.RawMessage `json:"data"`
	}
	if err := decodeJSONBody(w, r, 2<<20, &body, false); err != nil || strings.TrimSpace(body.Event) == "" {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ignored", "reason": "No event specified"})
		return
	}

	var instanceID, tenantID string
	var instanceAIEnabled bool
	err := s.crm.Pool.QueryRow(r.Context(), `
		SELECT id::text, tenant_id::text, is_ai_enabled FROM whatsapp_instances WHERE instance_key = $1 LIMIT 1`,
		strings.TrimSpace(body.Instance)).Scan(&instanceID, &tenantID, &instanceAIEnabled)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]string{"status": "skipped", "reason": "Instance not registered"})
		return
	}

	switch body.Event {
	case "CONNECTION_UPDATE":
		var d struct {
			State  string `json:"state"`
			Status string `json:"status"`
		}
		_ = json.Unmarshal(body.Data, &d)
		state := defaultString(d.State, defaultString(d.Status, "close"))
		if state == "open" {
			_, _ = s.crm.Pool.Exec(r.Context(), `UPDATE whatsapp_instances SET status = $1, last_connected_at = NOW(), updated_at = NOW() WHERE id = $2::uuid`, state, instanceID)
		} else {
			_, _ = s.crm.Pool.Exec(r.Context(), `UPDATE whatsapp_instances SET status = $1, updated_at = NOW() WHERE id = $2::uuid`, state, instanceID)
		}
		s.crm.Hub.Emit("instance:status", tenantID, map[string]any{"instanceKey": body.Instance, "status": state})
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "event": body.Event})
		return

	case "QRCODE_UPDATED":
		var d struct {
			Base64 string `json:"base64"`
			QRCode struct {
				Base64 string `json:"base64"`
			} `json:"qrcode"`
		}
		_ = json.Unmarshal(body.Data, &d)
		qr := defaultString(d.QRCode.Base64, d.Base64)
		if qr != "" {
			_, _ = s.crm.Pool.Exec(r.Context(), `UPDATE whatsapp_instances SET qrcode = $1, status = 'connecting', updated_at = NOW() WHERE id = $2::uuid`, qr, instanceID)
			s.crm.Hub.Emit("instance:status", tenantID, map[string]any{"instanceKey": body.Instance, "status": "connecting", "hasQrCode": true})
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "event": body.Event})
		return

	case "MESSAGES_UPSERT":
		var msgData struct {
			Key struct {
				ID        string `json:"id"`
				FromMe    bool   `json:"fromMe"`
				RemoteJid string `json:"remoteJid"`
			} `json:"key"`
			PushName string `json:"pushName"`
			Message  struct {
				Conversation        string `json:"conversation"`
				ExtendedTextMessage struct {
					Text string `json:"text"`
				} `json:"extendedTextMessage"`
				ImageMessage struct {
					Caption string `json:"caption"`
				} `json:"imageMessage"`
			} `json:"message"`
		}
		_ = json.Unmarshal(body.Data, &msgData)
		if msgData.Key.RemoteJid == "" || strings.Contains(msgData.Key.RemoteJid, "@g.us") || strings.HasPrefix(msgData.Key.RemoteJid, "status") {
			writeJSON(w, http.StatusOK, map[string]string{"status": "skipped", "reason": "Ignored source"})
			return
		}
		rawNumber := strings.TrimSuffix(msgData.Key.RemoteJid, "@s.whatsapp.net")
		pushName := defaultString(msgData.PushName, "Contato WhatsApp")
		text := defaultString(msgData.Message.Conversation, defaultString(msgData.Message.ExtendedTextMessage.Text, defaultString(msgData.Message.ImageMessage.Caption, "[Mensagem]")))

		optOut := crm.IsOptOutMessage(text)
		var contactID string
		err := s.crm.Pool.QueryRow(r.Context(), `SELECT id::text FROM contacts WHERE tenant_id = $1::uuid AND number = $2 LIMIT 1`, tenantID, rawNumber).Scan(&contactID)
		if err != nil {
			_ = s.crm.Pool.QueryRow(r.Context(), `
				INSERT INTO contacts (tenant_id, name, number, opt_out, opt_out_at)
				VALUES ($1::uuid, $2, $3, $4, CASE WHEN $4 THEN NOW() ELSE NULL END)
				RETURNING id::text`, tenantID, pushName, rawNumber, optOut).Scan(&contactID)
		} else if optOut {
			_, _ = s.crm.Pool.Exec(r.Context(), `UPDATE contacts SET opt_out = true, opt_out_at = NOW(), updated_at = NOW() WHERE id = $1::uuid`, contactID)
		}

		var ticketID string
		var ticketAIHandled bool
		err = s.crm.Pool.QueryRow(r.Context(), `SELECT id::text, is_ai_handled FROM tickets WHERE tenant_id = $1::uuid AND contact_id = $2::uuid AND status != 'closed' ORDER BY created_at DESC LIMIT 1`, tenantID, contactID).Scan(&ticketID, &ticketAIHandled)
		if err != nil {
			protocol := fmt.Sprintf("DM-%d", time.Now().Unix())
			ticketAIHandled = instanceAIEnabled
			_ = s.crm.Pool.QueryRow(r.Context(), `
				INSERT INTO tickets (tenant_id, contact_id, whatsapp_id, protocol, status, last_message, last_message_at, unread_messages, is_ai_handled)
				VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'pending', $5, NOW(), 1, $6)
				RETURNING id::text`, tenantID, contactID, instanceID, protocol, text, ticketAIHandled).Scan(&ticketID)
		} else {
			_, _ = s.crm.Pool.Exec(r.Context(), `
				UPDATE tickets SET last_message = $1, last_message_at = NOW(), unread_messages = unread_messages + 1, updated_at = NOW()
				WHERE id = $2::uuid`, text, ticketID)
		}

		msgID := defaultString(msgData.Key.ID, fmt.Sprintf("wh-%d", time.Now().UnixNano()))
		_, _ = s.crm.Pool.Exec(r.Context(), `
			INSERT INTO messages (tenant_id, ticket_id, contact_id, message_id, from_me, body, media_type, status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, 'chat', 'received')`,
			tenantID, ticketID, contactID, msgID, msgData.Key.FromMe, text)

		s.crm.Hub.Emit("message:new", tenantID, map[string]any{
			"ticketId":    ticketID,
			"contactName": pushName,
			"body":        text,
		})

		if !msgData.Key.FromMe && !optOut && (instanceAIEnabled || ticketAIHandled) && s.crm.GeminiAPIKey != "" {
			instKey := strings.TrimSpace(body.Instance)
			go func(tID, cID, tkID, name, num, q, ik string) {
				aiCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				reply, source, _ := s.generateRAGReply(aiCtx, tID, name, q)
				if strings.TrimSpace(reply) == "" {
					return
				}
				sentID, sendErr := s.crm.Evolution.SendText(aiCtx, ik, num, reply, 1200)
				if sendErr != nil {
					s.logger.Warn("falha ao enviar auto-resposta IA", "erro", sendErr)
					return
				}
				meta, _ := json.Marshal(map[string]string{"source": source, "engine": "gemini-2.5-flash+rag"})
				_, _ = s.crm.Pool.Exec(aiCtx, `
					INSERT INTO messages (tenant_id, ticket_id, contact_id, message_id, from_me, body, media_type, status, is_ai_generated, ai_metadata)
					VALUES ($1::uuid, $2::uuid, $3::uuid, $4, true, $5, 'chat', 'sent', true, $6::jsonb)`,
					tID, tkID, cID, sentID, reply, string(meta))
				_, _ = s.crm.Pool.Exec(aiCtx, `UPDATE tickets SET last_message = $1, last_message_at = NOW(), updated_at = NOW() WHERE id = $2::uuid`, reply, tkID)
				s.crm.Hub.Emit("message:new", tID, map[string]any{"ticketId": tkID, "contactName": name, "body": reply, "fromMe": true, "isAiGenerated": true})
			}(tenantID, contactID, ticketID, pushName, rawNumber, text, instKey)
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleServeSPA(w http.ResponseWriter, r *http.Request) {
	if s.crm == nil || s.crm.PublicDir == "" || strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "not_found", "rota não encontrada")
		return
	}

	cleanPath := filepath.Clean(r.URL.Path)
	if cleanPath != "/" {
		target := filepath.Join(s.crm.PublicDir, strings.TrimPrefix(cleanPath, "/"))
		if st, err := os.Stat(target); err == nil && !st.IsDir() {
			http.ServeFile(w, r, target)
			return
		}
	}

	indexPath := filepath.Join(s.crm.PublicDir, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "frontend SPA não encontrado")
		return
	}
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	http.ServeFile(w, r, indexPath)
}
