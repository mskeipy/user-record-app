package consumer

import (
	"encoding/json"
	"log"
	"user-record-app/pkg/job/rabbitmq/consumer"
	"user-record-app/pkg/mail"
)

func HandleResetPasswordMessage(msg []byte) {
	var payload consumer.ResetPasswordPayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		log.Println("Failed to parse message:", err)
		return
	}

	body, err := mail.RenderTemplate("reset.html", payload)
	if err != nil {
		log.Println("Failed to render template:", err)
		return
	}

	mail.Send(payload.Email, "Reset your password", body)
}
