package metadata

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/stretchr/testify/assert"

	authenticationV1 "github.com/Mikdad-Force/Ghost/api/gen/go/authentication/service/v1"
	identityV1 "github.com/Mikdad-Force/Ghost/api/gen/go/identity/service/v1"
)

func TestNewContext_FromContext_RoundTrip(t *testing.T) {
	// Round-trip test with an empty OperatorMetadata
	info := &authenticationV1.OperatorMetadata{}
	b, err := EncodeOperatorMetadata(info)
	ctx2 := metadata.NewServerContext(context.Background(), metadata.Metadata{
		mdOperatorKey: []string{b},
	})

	_, err = FromServerContext(ctx2)
	assert.Equal(t, err, ErrNoOperatorHeader)
}

func TestFromContext_MissingOrInvalid(t *testing.T) {
	// Missing header
	got, err := FromServerContext(context.Background())
	assert.Error(t, err)
	assert.Nil(t, got)

	// Invalid base64
	ctx := metadata.AppendToClientContext(context.Background(), mdOperatorKey, "not-base64")
	got, err = FromServerContext(ctx)
	assert.Error(t, err)
	assert.Nil(t, got)

	// Valid base64 but not valid proto bytes
	bad := base64.RawStdEncoding.EncodeToString([]byte("not-proto-bytes"))
	ctx = metadata.AppendToClientContext(context.Background(), mdOperatorKey, bad)
	got, err = FromServerContext(ctx)
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestNewContext_FromContext_InvalidData(t *testing.T) {
	// Round-trip test with an empty OperatorMetadata
	info := &authenticationV1.OperatorMetadata{
		UserId:    uint64(123),
		TenantId:  uint64(456),
		OrgUnitId: uint64(789),
		DataScope: identityV1.DataScope_ALL,
		RoleIds:   []uint64{1},
	}
	b, err := EncodeOperatorMetadata(info)
	ctx2 := metadata.NewServerContext(context.Background(), metadata.Metadata{
		mdOperatorKey: []string{b},
	})

	got, err := FromServerContext(ctx2)
	assert.NoError(t, err)
	assert.NotNil(t, got)
	assert.Equal(t, info.UserId, got.UserId)
	assert.Equal(t, info.TenantId, got.TenantId)
	assert.Equal(t, info.OrgUnitId, got.OrgUnitId)
	assert.Equal(t, info.DataScope, got.DataScope)
	assert.Equal(t, info.RoleIds, got.RoleIds)
}

func TestNewContext_FromServerContext_RoundTrip(t *testing.T) {
	// NewContext writes to the server context; FromServerContext should read back the same operator fields.
	info := &authenticationV1.OperatorMetadata{
		UserId:    uint64(123),
		TenantId:  uint64(456),
		OrgUnitId: uint64(789),
		DataScope: identityV1.DataScope_ALL,
		RoleIds:   []uint64{1},
	}
	ctx, err := NewContext(context.Background(), info)
	assert.NoError(t, err)

	got, err := FromServerContext(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, got)
	assert.Equal(t, info.UserId, got.UserId)
	assert.Equal(t, info.TenantId, got.TenantId)
	assert.Equal(t, info.OrgUnitId, got.OrgUnitId)
	assert.Equal(t, info.DataScope, got.DataScope)
	assert.Equal(t, info.RoleIds, got.RoleIds)
}

func TestNewContext_PreservesExistingServerMetadata(t *testing.T) {
	// NewContext uses merge semantics: it must not overwrite other metadata keys already in the server context.
	pre := metadata.NewServerContext(context.Background(), metadata.Metadata{
		"x-md-global-other": []string{"keep"},
	})
	info := &authenticationV1.OperatorMetadata{UserId: 1}
	ctx, err := NewContext(pre, info)
	assert.NoError(t, err)

	md, ok := metadata.FromServerContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, "keep", md.Get("x-md-global-other"))
	assert.NotEmpty(t, md.Get(mdOperatorKey))
}
