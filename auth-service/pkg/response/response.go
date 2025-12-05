package response

type Success struct {
	Data    interface{} `json:"data,omitempty"`
	Message interface{} `json:"message,omitempty"`
}

type Error struct {
	Code    int         `json:"code"`
	Message interface{} `json:"message"`
	Error   string      `json:"error,omitempty"`
}