package mail

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

type Mail struct {
	To      []string
	Subject string
	Body    string
	// Source identifies the product action that generated the email. It is
	// audit metadata only and is not included in the outgoing message.
	Source string
}

type deliveryRecipient struct {
	email string
	kind  RecipientKind
}

func (mail *Mail) BuildMessage() []byte {
	message := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n"
	message += fmt.Sprintf("From: Recruitment Automation System IITK<%s>\r\n", sender)
	message += fmt.Sprintf("Subject: %s | Recruitment Automation System\r\n", mail.Subject)

	// If mass mailing, BCC all the users
	if len(mail.To) == 1 {
		message += fmt.Sprintf("To: %s\r\n\r\n", mail.To[0])
	} else {
		message += fmt.Sprintf("To: Undisclosed Recipients<%s>\r\n\r\n", webteam)
	}

	message += strings.Replace(mail.Body, "\n", "<br>", -1)
	message += "<br><br>--<br>Recruitment Automation System<br>"
	message += "Indian Institute of Technology Kanpur<br><br>"
	message += "<small>This is an auto-generated email. Please do not reply.</small>"

	return []byte(message)
}

func Service(mailQueue chan Mail) {
	addr := fmt.Sprintf("%s:%s", host, port)
	auth := smtp.PlainAuth("", user, pass, host)

	for outgoingMail := range mailQueue {
		message := outgoingMail.BuildMessage()
		recipients := recipientsForDelivery(outgoingMail.To)
		if len(recipients) == 0 {
			logrus.Error("Skipping mail with no recipients")
			continue
		}

		batchSize := batch
		if batchSize < 1 {
			batchSize = 1
		}
		correlationID := newCorrelationID()

		for batchIndex, recipientBatch := range batchRecipients(recipients, batchSize) {
			batchID := fmt.Sprintf("%s-%d", correlationID, batchIndex+1)
			logs, err := createMailLogs(correlationID, batchID, outgoingMail.Source, recipientBatch)
			if err != nil {
				// Preserve existing mail behaviour if audit logging has a transient
				// write failure. The failure is surfaced in application logs.
				logrus.Errorf("Could not create mail logs for batch %s: %v", batchID, err)
			}

			if err := updateMailLogs(logs, MailProcessing, nil); err != nil {
				logrus.Errorf("Could not mark mail logs as processing for batch %s: %v", batchID, err)
			}

			emailBatch := make([]string, len(recipientBatch))
			for i, recipient := range recipientBatch {
				emailBatch[i] = recipient.email
			}

			if err := smtp.SendMail(addr, auth, sender, emailBatch, message); err != nil {
				logrus.Errorf("Error sending mail: %v", emailBatch)
				logrus.Errorf("Error: %v", err)
				if updateErr := updateMailLogs(logs, MailFailed, err); updateErr != nil {
					logrus.Errorf("Could not mark failed mail logs for batch %s: %v", batchID, updateErr)
				}
			} else if err := updateMailLogs(logs, MailSent, nil); err != nil {
				logrus.Errorf("Could not mark sent mail logs for batch %s: %v", batchID, err)
			}

			time.Sleep(1 * time.Second)
		}
	}
}

func recipientsForDelivery(to []string) []deliveryRecipient {
	recipients := make([]deliveryRecipient, 0, len(to)+1)
	seen := make(map[string]bool)
	addRecipient := func(email string, kind RecipientKind) {
		email = strings.TrimSpace(email)
		if email == "" || seen[email] {
			return
		}
		seen[email] = true
		recipients = append(recipients, deliveryRecipient{email: email, kind: kind})
	}

	for _, email := range to {
		addRecipient(email, RecipientTo)
	}
	addRecipient(webteam, RecipientMonitorCopy)
	return recipients
}

func batchRecipients(recipients []deliveryRecipient, batchSize int) [][]deliveryRecipient {
	batches := make([][]deliveryRecipient, 0, (len(recipients)+batchSize-1)/batchSize)
	for i := 0; i < len(recipients); i += batchSize {
		end := i + batchSize
		if end > len(recipients) {
			end = len(recipients)
		}
		batches = append(batches, recipients[i:end])
	}
	return batches
}

func createMailLogs(correlationID, batchID, source string, recipients []deliveryRecipient) ([]MailLog, error) {
	if strings.TrimSpace(source) == "" {
		source = "unspecified"
	}

	logs := make([]MailLog, 0, len(recipients))
	for _, recipient := range recipients {
		logs = append(logs, MailLog{
			CorrelationID:  correlationID,
			RecipientEmail: recipient.email,
			RecipientKind:  recipient.kind,
			SenderEmail:    sender,
			Source:         source,
			Status:         MailQueued,
			AttemptNumber:  1,
			BatchID:        batchID,
			SMTPHost:       host,
		})
	}

	if err := db.Create(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func updateMailLogs(logs []MailLog, status MailStatus, sendErr error) error {
	if len(logs) == 0 {
		return nil
	}

	ids := make([]uint, len(logs))
	for i, log := range logs {
		ids[i] = log.ID
	}

	now := time.Now()
	updates := map[string]interface{}{"status": status}
	switch status {
	case MailProcessing:
		updates["started_at"] = now
	case MailSent:
		updates["sent_at"] = now
	case MailFailed:
		updates["failed_at"] = now
		updates["error_message"] = truncatedError(sendErr)
	}
	return db.Model(&MailLog{}).Where("id IN ?", ids).Updates(updates).Error
}

func truncatedError(err error) string {
	if err == nil {
		return ""
	}
	const maxErrorLength = 2048
	message := err.Error()
	if len(message) > maxErrorLength {
		return message[:maxErrorLength]
	}
	return message
}

func newCorrelationID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		// The timestamp fallback still links all records for this request if the
		// operating system cannot provide secure random bytes.
		return fmt.Sprintf("fallback-%d", time.Now().UnixNano())
	}
	encoded := hex.EncodeToString(bytes)
	return fmt.Sprintf("%s-%s-%s-%s-%s", encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32])
}
