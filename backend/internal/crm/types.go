package crm

import (
	"encoding/json"
	"time"
)

type ContactSummary struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Number        string          `json:"number"`
	ProfilePicURL *string         `json:"profilePicUrl,omitempty"`
	OptOut        bool            `json:"optOut"`
	Tags          json.RawMessage `json:"tags"`
}

type UserSummary struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type QueueSummary struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type WhatsappSummary struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Phone  *string `json:"phone,omitempty"`
	Status string  `json:"status"`
}

type TicketItem struct {
	ID             string          `json:"id"`
	Protocol       string          `json:"protocol"`
	Status         string          `json:"status"`
	UnreadMessages int             `json:"unreadMessages"`
	LastMessage    *string         `json:"lastMessage,omitempty"`
	LastMessageAt  time.Time       `json:"lastMessageAt"`
	IsAIHandled    bool            `json:"isAiHandled"`
	CreatedAt      time.Time       `json:"createdAt"`
	Contact        ContactSummary  `json:"contact"`
	User           *UserSummary    `json:"user,omitempty"`
	Queue          *QueueSummary   `json:"queue,omitempty"`
	Whatsapp       WhatsappSummary `json:"whatsapp"`
}

type MessageItem struct {
	ID            string          `json:"id"`
	TenantID      string          `json:"tenantId"`
	TicketID      string          `json:"ticketId"`
	ContactID     string          `json:"contactId"`
	MessageID     string          `json:"messageId"`
	FromMe        bool            `json:"fromMe"`
	Body          string          `json:"body"`
	MediaType     string          `json:"mediaType"`
	MediaURL      *string         `json:"mediaUrl,omitempty"`
	Status        string          `json:"status"`
	Ack           *string         `json:"ack,omitempty"`
	IsAIGenerated bool            `json:"isAiGenerated"`
	AIMetadata    json.RawMessage `json:"aiMetadata,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

type KanbanCard struct {
	ID              string          `json:"id"`
	LaneID          string          `json:"laneId"`
	Title           string          `json:"title"`
	Value           string          `json:"value"`
	Position        int             `json:"position"`
	Tags            json.RawMessage `json:"tags"`
	ExpectedCloseAt *time.Time      `json:"expectedCloseAt,omitempty"`
	Contact         ContactSummary  `json:"contact"`
	User            *UserSummary    `json:"user,omitempty"`
}

type KanbanLane struct {
	ID         string       `json:"id"`
	TenantID   string       `json:"tenantId"`
	Title      string       `json:"title"`
	Color      string       `json:"color"`
	Position   int          `json:"position"`
	CreatedAt  time.Time    `json:"createdAt"`
	UpdatedAt  time.Time    `json:"updatedAt"`
	TotalValue float64      `json:"totalValue"`
	CardsCount int          `json:"cardsCount"`
	Cards      []KanbanCard `json:"cards"`
}

type QueueItem struct {
	ID                 string          `json:"id"`
	TenantID           string          `json:"tenantId"`
	Name               string          `json:"name"`
	Color              string          `json:"color"`
	GreetingMessage    *string         `json:"greetingMessage,omitempty"`
	OutOfHoursMessage  *string         `json:"outOfHoursMessage,omitempty"`
	Schedules          json.RawMessage `json:"schedules,omitempty"`
	Order              int             `json:"order"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
}

type FlowItem struct {
	ID              string          `json:"id"`
	TenantID        string          `json:"tenantId"`
	Name            string          `json:"name"`
	Description     *string         `json:"description,omitempty"`
	TriggerType     string          `json:"triggerType"`
	TriggerKeywords json.RawMessage `json:"triggerKeywords"`
	Nodes           json.RawMessage `json:"nodes"`
	Edges           json.RawMessage `json:"edges"`
	Active          bool            `json:"active"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}

type KnowledgeDoc struct {
	ID        string          `json:"id"`
	TenantID  string          `json:"tenantId"`
	Title     string          `json:"title"`
	Category  string          `json:"category"`
	Content   string          `json:"content"`
	IsActive  bool            `json:"isActive"`
	HitCount  int             `json:"hitCount"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type ContactItem struct {
	ID         string          `json:"id"`
	TenantID   string          `json:"tenantId"`
	Name       string          `json:"name"`
	Number     string          `json:"number"`
	Email      *string         `json:"email,omitempty"`
	Document   *string         `json:"document,omitempty"`
	OptOut     bool            `json:"optOut"`
	Tags       json.RawMessage `json:"tags"`
	ExtraInfo  json.RawMessage `json:"extraInfo,omitempty"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

type InstanceItem struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenantId"`
	Name            string     `json:"name"`
	InstanceKey     string     `json:"instanceKey"`
	Phone           *string    `json:"phone,omitempty"`
	Status          string     `json:"status"`
	QRCode          *string    `json:"qrcode,omitempty"`
	IsDefault       bool       `json:"isDefault"`
	IsAIEnabled     bool       `json:"isAiEnabled"`
	LastConnectedAt *time.Time `json:"lastConnectedAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

type QuickReplyItem struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	Shortcut  string    `json:"shortcut"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type DashboardQueueStat struct {
	QueueID   string `json:"queueId"`
	QueueName string `json:"queueName"`
	Color     string `json:"color"`
	Count     int    `json:"count"`
}

type DashboardMetrics struct {
	OpenTickets       int                  `json:"openTickets"`
	PendingTickets    int                  `json:"pendingTickets"`
	ClosedTickets     int                  `json:"closedTickets"`
	AIHandledTickets  int                  `json:"aiHandledTickets"`
	TotalContacts     int                  `json:"totalContacts"`
	OptOutContacts    int                  `json:"optOutContacts"`
	ConnectedDevices  int                  `json:"connectedDevices"`
	TotalDevices      int                  `json:"totalDevices"`
	KanbanCardsCount  int                  `json:"kanbanCardsCount"`
	PipelineValue     float64              `json:"pipelineValue"`
	QueueDistribution []DashboardQueueStat `json:"queueDistribution"`
}
