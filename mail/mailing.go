package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"nft-marketplace/config"
	"nft-marketplace/pkg/logger"

	"gopkg.in/gomail.v2"
)

// EmailData - entity
type EmailData struct {
	UserName      string
	EmailID       string
	UserRole      string
	SecureFormURL string
}

// SendEmail  sends email with HTML template
func SendEmail(to string, subject string, data EmailData, templatePath string) error {
	logger.Info("<--- SendEmail Starts --->")
	defer logger.Info("<--- SendEmail Ends --->")

	var credentials config.MailCredentials
	credentials.Host = config.AppConfig.MailCredentials.Host
	credentials.Port = config.AppConfig.MailCredentials.Port
	credentials.Sender = config.AppConfig.MailCredentials.Sender
	credentials.Password = config.AppConfig.MailCredentials.Password
	credentials.From = config.AppConfig.MailCredentials.From

	data.SecureFormURL = fmt.Sprintf("%s%s",
		config.AppConfig.MailCredentials.BaseUrl,
		data.SecureFormURL,
	)

	// Read and parse the template file
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return fmt.Errorf("failed to parse email template: %w", err)
	}

	var bodyBuffer bytes.Buffer
	if parseErr := tmpl.Execute(&bodyBuffer, data); parseErr != nil {
		return fmt.Errorf("failed to execute template: %w", parseErr)
	}

	// Initialize the email message
	message := gomail.NewMessage()
	message.SetHeader("From", credentials.Sender)
	message.SetHeader("To", to)
	message.SetHeader("Subject", subject)
	message.SetBody("text/html", bodyBuffer.String())

	// Set up SMTP dialer
	dialer := gomail.NewDialer(credentials.Host, credentials.Port, credentials.Sender, credentials.Password)

	// Send the email
	if sendErr := dialer.DialAndSend(message); sendErr != nil {
		return fmt.Errorf("failed to send email: %w", sendErr)
	}

	return nil
}
