package mailer

import "errors"

type mailtrapClient struct {
	fromEmail string
	apiKey    string
}

func NewMailtrapClient(apiKey, fromEmail string) (mailtrapClient, error) {

	if apiKey == "" {
		return mailtrapClient{}, errors.New("API key is required")
	}

	return mailtrapClient{
		apiKey:    apiKey,
		fromEmail: fromEmail,
	}, nil
}

func (c mailtrapClient) Send(templateName, subject, to string, data any, isHTML bool) error {
	// Here you would implement the logic to send an email using Mailtrap's API.
	// This is a placeholder implementation for demonstration purposes.
	return nil
}
