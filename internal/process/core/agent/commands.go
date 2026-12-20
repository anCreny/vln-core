package agent

// основа команды

type Command struct {
	ID        string           `json:"id"`
	Direction commandDirection `json:"direction"`
	Type      commandType      `json:"type"`
	Payload   any              `json:"payload"`
}

type commandDirection string

const (
	CommandDirectionRequest  = "request"
	CommandDirectionResponse = "response"
)

type commandType string

const (
	CommandTypePing = "ping"
)
