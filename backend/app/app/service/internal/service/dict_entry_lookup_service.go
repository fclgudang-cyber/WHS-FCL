package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	appV1 "github.com/Mikdad-Force/Ghost/api/gen/go/app/service/v1"
	dictV1 "github.com/Mikdad-Force/Ghost/api/gen/go/dict/service/v1"
)

// DictEntryLookup is the app-side read-only dictionary query facade: exposes only ListByTypeCode,
// delegating requests to the core DictEntryService gRPC client. It holds no write operations,
// so even though the core client supports Create/Update/Delete, this facade does not expose them.
type DictEntryLookup struct {
	appV1.DictEntryLookupHTTPServer

	dictEntryServiceClient dictV1.DictEntryServiceClient

	log *log.Helper
}

func NewDictEntryLookup(
	ctx *bootstrap.Context,
	dictEntryServiceClient dictV1.DictEntryServiceClient,
) *DictEntryLookup {
	return &DictEntryLookup{
		dictEntryServiceClient: dictEntryServiceClient,
		log:                    ctx.NewLoggerHelper("dict/service/app-service"),
	}
}

func (s *DictEntryLookup) ListByTypeCode(ctx context.Context, req *dictV1.ListDictEntryByTypeCodeRequest) (*dictV1.ListDictEntryByTypeCodeResponse, error) {
	return s.dictEntryServiceClient.ListByTypeCode(ctx, req)
}
