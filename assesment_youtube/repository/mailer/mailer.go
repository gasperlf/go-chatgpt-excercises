package mailer

import "embed"

//go:embed templates
var templates embed.FS

const (
	FromName            = "RepositoryPatternDemo"
	MaxRetries          = 3
	UserWelcomeTemplate = "user_welcome.tmpl"
)

type Client interface {
	Send(templateName, subject, to string, data any, isHTML bool) error
}
