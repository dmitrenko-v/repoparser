package services

import (
	"fmt"
	"net/smtp"
)

type Notifier interface {
	SendNotificaiton(recepient string, notification string) error
}

type emailNotifier struct {
	senderEmail  string
	smtpPassword string
	smtpHost     string
	smtpPort     string
}

func NewEmailNotifier(
	senderEmail string,
	smtpPassword string,
	smtpHost string,
	smtpPort string,
) Notifier {
	return &emailNotifier{
		senderEmail:  senderEmail,
		smtpPassword: smtpPassword,
		smtpHost:     smtpHost,
		smtpPort:     smtpPort,
	}
}

func (emailNotifier *emailNotifier) SendNotificaiton(recepient string, notification string) error {
	smtpAuth := smtp.PlainAuth("", emailNotifier.senderEmail, emailNotifier.smtpPassword, emailNotifier.smtpHost)
	to := []string{recepient}
	const subject = "Confirm your subscribtion to github repo updates\n"
	message := fmt.Appendf(nil, "%s\n%s", subject, notification)

	smtpServerAddr := fmt.Sprintf("%s:%s", emailNotifier.smtpHost, emailNotifier.smtpPort)
	err := smtp.SendMail(smtpServerAddr, smtpAuth, emailNotifier.senderEmail, to, message)

	if err != nil {
		return fmt.Errorf("error sending email: %w", err)
	}

	return nil
}
