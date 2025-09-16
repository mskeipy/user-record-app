package consumer

import (
	"html/template"
)

type ResetPasswordPayload struct {
	Email     string       `json:"email"`
	Name      string       `json:"name"`
	ResetLink template.URL `json:"reset_link"`
}
