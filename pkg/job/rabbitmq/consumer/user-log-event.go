package consumer

type UserLogsPayload struct {
	UserID     string `json:"user_id"`
	Event      string `json:"event"`
	Data       string `json:"data"`
	Timestamps string `json:"timestamps"`
}
