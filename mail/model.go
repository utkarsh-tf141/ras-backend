package mail

import (
	"time"

	"gorm.io/gorm"
)

type MailStatus string

const (
	MailQueued     MailStatus = "queued"
	MailProcessing MailStatus = "processing"
	// MailSent means the configured SMTP server accepted the message. It does
	// not assert inbox delivery, bounce handling, or that the recipient read it.
	MailSent   MailStatus = "sent"
	MailFailed MailStatus = "failed"
)

type RecipientKind string

const (
	RecipientTo          RecipientKind = "to"
	RecipientMonitorCopy RecipientKind = "monitor_copy"
)

// MailLog is an audit record for one recipient and one SMTP send attempt.
// Deliberately do not add subject or body fields here: some existing emails
// contain credentials and OTPs, which must never be written to this log.
type MailLog struct {
	gorm.Model
	CorrelationID  string        `gorm:"size:36;not null;index" json:"correlation_id"`
	RecipientEmail string        `gorm:"size:320;not null;index" json:"recipient_email"`
	RecipientKind  RecipientKind `gorm:"size:20;not null;index" json:"recipient_kind"`
	SenderEmail    string        `gorm:"size:320;not null" json:"sender_email"`
	Source         string        `gorm:"size:100;not null;index" json:"source"`
	Status         MailStatus    `gorm:"size:20;not null;index" json:"status"`
	AttemptNumber  uint          `gorm:"not null;default:1" json:"attempt_number"`
	BatchID        string        `gorm:"size:64;not null;index" json:"batch_id"`
	SMTPHost       string        `gorm:"size:255;not null" json:"smtp_host"`
	ErrorMessage   string        `gorm:"type:text" json:"error_message"`
	StartedAt      *time.Time    `json:"started_at"`
	SentAt         *time.Time    `json:"sent_at"`
	FailedAt       *time.Time    `json:"failed_at"`
}
