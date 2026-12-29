package crm

import (
	"sync"
	"time"
)

// ServerEvent representa um evento em tempo real enviado via SSE aos atendentes do tenant.
type ServerEvent struct {
	Type      string    `json:"type"`
	TenantID  string    `json:"tenantId"`
	Timestamp time.Time `json:"timestamp"`
	Payload   any       `json:"payload,omitempty"`
}

// EventHub gerencia assinaturas SSE em memória isoladas por tenant.
type EventHub struct {
	mu   sync.RWMutex
	subs map[chan ServerEvent]string
}

func NewEventHub() *EventHub {
	return &EventHub{
		subs: make(map[chan ServerEvent]string),
	}
}

func (h *EventHub) Subscribe(tenantID string) (<-chan ServerEvent, func()) {
	ch := make(chan ServerEvent, 32)
	h.mu.Lock()
	h.subs[ch] = tenantID
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		if _, ok := h.subs[ch]; ok {
			delete(h.subs, ch)
			close(ch)
		}
		h.mu.Unlock()
	}
}

func (h *EventHub) Emit(eventType, tenantID string, payload any) {
	evt := ServerEvent{
		Type:      eventType,
		TenantID:  tenantID,
		Timestamp: time.Now().UTC(),
		Payload:   payload,
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch, subTenant := range h.subs {
		if subTenant != "" && subTenant != tenantID {
			continue
		}
		select {
		case ch <- evt:
		default:
			// Descarta evento antigo caso o cliente esteja lento, evitando bloquear o hub.
		}
	}
}
