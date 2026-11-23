package netutil

import (
	"context"
	"net/http"

	"github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// HeaderFromContext extracts HTTP request headers from the kratos context.
// Used by the service layer to read parameters passed via headers (e.g., captcha id/value).
// Returns nil if the context is not an HTTP transport or the request cannot be obtained.
func HeaderFromContext(ctx context.Context) http.Header {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return nil
	}
	htr, ok := tr.(khttp.Transporter)
	if !ok {
		return nil
	}
	req := htr.Request()
	if req == nil {
		return nil
	}
	return req.Header
}
