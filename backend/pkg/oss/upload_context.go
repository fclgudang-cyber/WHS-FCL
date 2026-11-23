package oss

import (
	"context"
	"io"
)

// uploadReaderKey is used to pass the streaming reader of an uploaded file between
// the HTTP handler and the service, avoiding loading the whole file into memory via
// a proto []byte field.
type uploadReaderCtxKey struct{}

// WithUploadReader injects the uploaded file's io.Reader and its declared byte size into the context.
// Called by the handler after parsing the multipart body; the service retrieves them via UploadReaderFromContext.
func WithUploadReader(ctx context.Context, reader io.Reader, size int64) context.Context {
	return context.WithValue(ctx, uploadReaderCtxKey{}, uploadReaderPayload{reader: reader, size: size})
}

// UploadReaderFromContext retrieves the injected upload reader and size.
// Returns (nil, 0) if none was injected.
func UploadReaderFromContext(ctx context.Context) (io.Reader, int64) {
	v, _ := ctx.Value(uploadReaderCtxKey{}).(uploadReaderPayload)
	return v.reader, v.size
}

type uploadReaderPayload struct {
	reader io.Reader
	size   int64
}
