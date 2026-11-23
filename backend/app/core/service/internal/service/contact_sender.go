package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

// ContactCodeSender deliver verification codes to phone/email.
// the default implementation LoggingContactSender only logs and does not connect to a real SMS/email gateway;
// to integrate a real gateway, provide a new implementation and replace the corresponding wiring line in wiring.go.
type ContactCodeSender interface {
	Send(ctx context.Context, dest, code string) error
}

// LoggingContactSender placeholder implementation that writes verification codes to the log.
type LoggingContactSender struct {
	log *log.Helper
}

func NewLoggingContactSender(ctx *bootstrap.Context) *LoggingContactSender {
	return &LoggingContactSender{
		log: ctx.NewLoggerHelper("contact-sender/logging/core-service"),
	}
}

func (s *LoggingContactSender) Send(_ context.Context, dest, code string) error {
	s.log.Infof("contact verification code (logging sender): dest=%s code=%s", dest, code)
	return nil
}
