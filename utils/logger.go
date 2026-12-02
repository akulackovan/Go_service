package utils

import (
	"fmt"
	"log"
	"mime"
	"net/smtp"
	"os"
)

func LogUserAction(action string, userID int) {
	log.Printf("[AUDIT] Action: %s | UserID: %d\n", action, userID)
}

func SendNotification(userEmail string, message string) {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	from := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")

	if smtpHost == "" || smtpPort == "" || from == "" || password == "" {
		log.Printf("[NOTIFICATION] To: %s | Msg: %s\n", userEmail, message)
		return
	}

	subjectText := "Тестовое письмо из Go"
	encodedSubject := mime.QEncoding.Encode("UTF-8", subjectText)

	headers := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=\"UTF-8\"\r\n\r\n",
		from, userEmail, encodedSubject,
	)

	body := fmt.Sprintf("[NOTIFICATION] Msg: %s\n", message)
	senderMsg := []byte(headers + body)

	auth := smtp.PlainAuth("", from, password, smtpHost)
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{userEmail}, senderMsg)
	if err != nil {
		log.Printf("Error send email to %s: %v", userEmail, err)
		return
	}

}

func HandleErrorAsync(contextMsg string, err error) {
	if err != nil {
		go func() {
			log.Printf("[ASYNC ERROR] %s: %v\n", contextMsg, fmt.Errorf("%w", err))
		}()
	}
}
