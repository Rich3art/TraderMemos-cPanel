package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
)

func setUserRoles(t *testing.T, s *api.Server, ownerToken string, userID string, roleIDs ...string) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"role_ids": roleIDs})
	require.NoError(t, err)
	rec := adminCall(t, s, http.MethodPut, "/admin/users/"+userID+"/roles", string(body), ownerToken)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func createRole(t *testing.T, s *api.Server, ownerToken string, name string, permissions ...string) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"name":        name,
		"description": "Created by test",
		"permissions": permissions,
	})
	require.NoError(t, err)
	rec := adminCall(t, s, http.MethodPost, "/admin/roles", string(body), ownerToken)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var out struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.NotEmpty(t, out.ID)
	return out.ID
}

func TestRolesEnforceServerSidePermissions(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "owner@example.com")
	member := registerAndLogin(t, s, "member@example.com")
	target, ok := findUser(listAdminUsers(t, s, owner), "member@example.com")
	require.True(t, ok)

	// Built-in read-only role is allowed to read trade/template data, but cannot
	// mutate it by calling the API directly.
	setUserRoles(t, s, owner, target.ID, "role-readonly-default")

	rec := do(s, http.MethodGet, "/api/v1/trades", "", member)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(s, http.MethodPost, "/api/v1/trades/regroup", `{}`, member)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())

	rec = do(s, http.MethodGet, "/api/v1/text-templates", "", member)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(s, http.MethodPost, "/api/v1/text-templates", `{"name":"Review","body":"Notes","scope":"journal"}`, member)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}

func TestFeedbackSubmitPermissionCanListOwnFeedback(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "owner-feedback@example.com")
	member := registerAndLogin(t, s, "member-feedback@example.com")
	target, ok := findUser(listAdminUsers(t, s, owner), "member-feedback@example.com")
	require.True(t, ok)

	feedbackRoleID := createRole(t, s, owner, "Feedback Submitter", "feedback.submit")
	setUserRoles(t, s, owner, target.ID, feedbackRoleID)

	rec := do(s, http.MethodPost, "/api/v1/feedback", `{"body":"Please check this panel.","page":"/playbook"}`, member)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	rec = do(s, http.MethodGet, "/api/v1/feedback", "", member)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var mine []map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &mine))
	require.Len(t, mine, 1)
	require.Equal(t, "Please check this panel.", mine[0]["body"])

	rec = adminCall(t, s, http.MethodGet, "/admin/roles", "", member)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}

func TestRolesPermissionsCatalogIncludesTemplates(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "owner@example.com")

	rec := adminCall(t, s, http.MethodGet, "/admin/permissions", "", owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var perms []struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &perms))
	seen := map[string]bool{}
	for _, perm := range perms {
		seen[perm.ID] = true
	}
	require.True(t, seen["menu.templates"])
	require.True(t, seen["templates.view"])
	require.True(t, seen["templates.manage"])
}
