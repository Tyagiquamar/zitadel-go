package authorization_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
)

type stubAuthCtx struct {
	authorized bool
	orgID      string
	userID     string
	role       string
	roleOrgID  string
	token      string
}

func (s *stubAuthCtx) IsAuthorized() bool { return s.authorized }
func (s *stubAuthCtx) OrganizationID() string {
	return s.orgID
}
func (s *stubAuthCtx) UserID() string { return s.userID }
func (s *stubAuthCtx) IsGrantedRole(role string) bool {
	return s.role == role
}
func (s *stubAuthCtx) IsGrantedRoleInProject(string, string, string) bool {
	return false
}
func (s *stubAuthCtx) IsGrantedRoleInOrganization(role, organizationID string) bool {
	return s.role == role && s.roleOrgID == organizationID
}
func (s *stubAuthCtx) SetToken(token string) { s.token = token }
func (s *stubAuthCtx) GetToken() string      { return s.token }

func TestContextHelpers_WithoutAuthContext(t *testing.T) {
	ctx := context.Background()

	assert.False(t, authorization.IsAuthorized(ctx))
	assert.Empty(t, authorization.OrganizationID(ctx))
	assert.Empty(t, authorization.UserID(ctx))
	assert.False(t, authorization.IsGrantedRole(ctx, "admin"))
	assert.False(t, authorization.IsGrantedRoleInOrganization(ctx, "admin", "org-1"))
}

func TestContextHelpers_WithAuthContext(t *testing.T) {
	ctx := authorization.WithAuthContext[authorization.Ctx](context.Background(), &stubAuthCtx{
		authorized: true,
		orgID:      "org-1",
		userID:     "user-1",
		role:       "admin",
		roleOrgID:  "org-1",
	})

	assert.True(t, authorization.IsAuthorized(ctx))
	assert.Equal(t, "org-1", authorization.OrganizationID(ctx))
	assert.Equal(t, "user-1", authorization.UserID(ctx))
	assert.True(t, authorization.IsGrantedRole(ctx, "admin"))
	assert.False(t, authorization.IsGrantedRole(ctx, "viewer"))
	assert.True(t, authorization.IsGrantedRoleInOrganization(ctx, "admin", "org-1"))
	assert.False(t, authorization.IsGrantedRoleInOrganization(ctx, "admin", "org-2"))
}
