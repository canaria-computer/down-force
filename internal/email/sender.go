/*
Copyright © 2025 canaria-computer
*/
package email

import (
	"fmt"
	"strings"

	mail "github.com/xhit/go-simple-mail/v2"
)

type EmailSender interface {
	Send(msg *mail.Email, recipients Recipients) error
	Close() error
}

type Recipients struct {
	To  []string
	Cc  []string
	Bcc []string
}

func (r Recipients) IsEmpty() bool {
	return len(r.To) == 0 && len(r.Cc) == 0 && len(r.Bcc) == 0
}

func (r Recipients) Validate() error {
	if r.IsEmpty() {
		return fmt.Errorf("at least one recipient is required (To, Cc, or Bcc)")
	}
	return nil
}

func AddRecipientsToMessage(msg *mail.Email, recipients Recipients) error {
	if err := recipients.Validate(); err != nil {
		return err
	}

	for _, to := range recipients.To {
		to = strings.TrimSpace(to)
		if to != "" {
			msg.AddTo(to)
		}
	}

	for _, cc := range recipients.Cc {
		cc = strings.TrimSpace(cc)
		if cc != "" {
			msg.AddCc(cc)
		}
	}

	for _, bcc := range recipients.Bcc {
		bcc = strings.TrimSpace(bcc)
		if bcc != "" {
			msg.AddBcc(bcc)
		}
	}

	return nil
}
