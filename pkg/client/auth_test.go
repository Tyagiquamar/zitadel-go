package client

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
)

type stubAuthCtx struct {
	authorized bool
	token      string
}

func (s *stubAuthCtx) IsAuthorized() bool                                 { return s.authorized }
func (s *stubAuthCtx) OrganizationID() string                             { return "" }
func (s *stubAuthCtx) UserID() string                                     { return "" }
func (s *stubAuthCtx) IsGrantedRole(string) bool                          { return false }
func (s *stubAuthCtx) IsGrantedRoleInProject(string, string, string) bool { return false }
func (s *stubAuthCtx) IsGrantedRoleInOrganization(string, string) bool {
	return false
}
func (s *stubAuthCtx) SetToken(token string) { s.token = token }
func (s *stubAuthCtx) GetToken() string      { return s.token }

func TestAuthorizedUserCtx_WithoutAuthContext(t *testing.T) {
	ctx := context.Background()
	got := AuthorizedUserCtx(ctx)
	assert.Equal(t, ctx, got)
	assert.Nil(t, got.Value(ctxOverwrite))
}

func TestAuthorizedUserCtx_WithAuthorizedContext(t *testing.T) {
	ctx := authorization.WithAuthContext[authorization.Ctx](context.Background(), &stubAuthCtx{
		authorized: true,
		token:      "Bearer test-token",
	})
	got := AuthorizedUserCtx(ctx)
	tok, ok := got.Value(ctxOverwrite).(*oauth2.Token)
	require.True(t, ok)
	assert.Equal(t, "test-token", tok.AccessToken)
}
