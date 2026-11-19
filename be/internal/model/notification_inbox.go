package model

import "encoding/json"

type InboxNotification struct {
	ID         string          `json:"id"`
	ProjectID  string          `json:"project_id"`
	TicketID   string          `json:"ticket_id"`
	WorkflowID string          `json:"workflow_id"`
	EventType  string          `json:"event_type"`
	Payload    json.RawMessage `json:"payload"`
	CreatedAt  string          `json:"created_at"`
	ReadAt     *string         `json:"read_at"`
}

type NotificationInbox struct {
	Notifications []*InboxNotification `json:"notifications"`
	Unread        int                  `json:"unread"`
	Total         int                  `json:"total"`
}

type InboxStatus string

const (
	InboxStatusAll    InboxStatus = "all"
	InboxStatusUnread InboxStatus = "unread"
	InboxStatusRead   InboxStatus = "read"
)

// ParseInboxStatus maps empty to all and rejects unknown (case-sensitive) values.
func ParseInboxStatus(s string) (InboxStatus, bool) {
	switch InboxStatus(s) {
	case "", InboxStatusAll:
		return InboxStatusAll, true
	case InboxStatusUnread:
		return InboxStatusUnread, true
	case InboxStatusRead:
		return InboxStatusRead, true
	}
	return "", false
}
