package contracts

import (
	"context"
	"time"
)

// MailAttachment represents a file attached to an email.
type MailAttachment struct {
	Filename string
	// ContentType is the MIME type. Empty means application/octet-stream.
	ContentType string
	Data        []byte
}

// Mail holds all data needed to send an email.
type Mail struct {
	// From is the sender ("noreply@acme.dev" or "Acme <noreply@acme.dev>").
	// Empty means the mailer's configured default.
	From string
	// ReplyTo is the reply address. Empty means the mailer's configured
	// default, if any.
	ReplyTo     string
	To, CC, BCC []string
	Subject     string
	HTMLBody    string
	TextBody    string
	Attachments []MailAttachment
	// Headers are extra message headers.
	Headers map[string]string
	// Tags group messages in the provider (SendGrid categories, Resend tags).
	Tags []string
	// Metadata is attached to the message in the provider (SendGrid
	// custom_args) and comes back in its event webhooks.
	Metadata map[string]string
}

// TemplateMail sends a template stored in the provider: the template holds
// the subject and the body, Data fills its variables.
type TemplateMail struct {
	From, ReplyTo string
	To, CC, BCC   []string
	TemplateID    string
	Data          map[string]any
	Attachments   []MailAttachment
	Headers       map[string]string
	Tags          []string
	Metadata      map[string]string
}

// SendResult identifies a sent or scheduled message in the provider.
type SendResult struct {
	// ID is the provider's message ID (SendGrid X-Message-Id, SMTP
	// Message-ID). Event webhooks carry it.
	ID string
	// ScheduleID is what Cancel takes. Set only by Schedule and
	// ScheduleTemplate (SendGrid: the batch ID); empty for immediate sends.
	ScheduleID string
}

// Mailer is the contract every email backend implements (e.g. ss-keel-mail).
type Mailer interface {
	Send(ctx context.Context, mail Mail) (SendResult, error)
}

// TemplateMailer is implemented by mailers that can send provider-stored
// templates. Detect it with a type assertion on a Mailer.
type TemplateMailer interface {
	SendTemplate(ctx context.Context, mail TemplateMail) (SendResult, error)
}

// BatchMailer is implemented by mailers that can send several messages in
// one provider call. Results are in the same order as mails.
type BatchMailer interface {
	SendBatch(ctx context.Context, mails []Mail) ([]SendResult, error)
}

// ScheduledMailer is implemented by mailers that can deliver a message at a
// later time and cancel it before then. Providers without scheduling do not
// implement it, so a scheduled message never goes out immediately by mistake.
type ScheduledMailer interface {
	Schedule(ctx context.Context, mail Mail, at time.Time) (SendResult, error)
	ScheduleTemplate(ctx context.Context, mail TemplateMail, at time.Time) (SendResult, error)
	Cancel(ctx context.Context, scheduleID string) error
}
