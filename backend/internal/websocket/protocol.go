package websocket

type MessageType string

const (
	TypeDispatch MessageType = "dispatch"
	TypeResult   MessageType = "result"
	TypeRegister MessageType = "register"
	TypePing     MessageType = "ping"
	TypePong     MessageType = "pong"
)

type DispatchMessage struct {
	Type        MessageType `json:"type"`
	TaskID      uint        `json:"task_id"`
	IssueID     uint        `json:"issue_id"`
	Version     string      `json:"version"`
	DownloadURL string      `json:"download_url"`
}

type ResultMessage struct {
	Type    MessageType `json:"type"`
	IssueID uint        `json:"issue_id"`
	Success bool        `json:"success"`
	Log     string      `json:"log"`
}

type RegisterMessage struct {
	Type MessageType `json:"type"`
	IP   string      `json:"ip"`
}

type BaseMessage struct {
	Type MessageType `json:"type"`
}
