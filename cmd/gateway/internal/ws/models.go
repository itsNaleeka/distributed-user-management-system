package ws

type IncomingMessage struct {
	Action    string         `json:"action"`
	RequestID string         `json:"request_id,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`
}

type OutgoingMessage struct {
	RequestID string `json:"request_id,omitempty"`
	Type      string `json:"type"`
	Event     string `json:"event,omitempty"`
	Payload   any    `json:"payload,omitempty"`
	Error     string `json:"error,omitempty"`
}
