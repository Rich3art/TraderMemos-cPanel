package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
)

type subscriptionPackage struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	PublicURL string `json:"public_url"`
}

type userSubscription struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	PackageID string `json:"package_id"`
	RoleID    string `json:"role_id"`
	Status    string `json:"status"`
}

func createSubscriptionPackage(t *testing.T, s *api.Server, ownerToken, slug string, published bool) subscriptionPackage {
	t.Helper()
	body := `{
		"slug":"` + slug + `",
		"name":"Pro Trader",
		"role_id":"role-member-default",
		"price":199.99,
		"currency":"USD",
		"image_url":"https://example.com/pro.png",
		"description":"Full journal access",
		"features":["Journaling","Analytics"],
		"access_days":30,
		"published":` + boolJSON(published) + `
	}`
	rec := adminCall(t, s, http.MethodPost, "/admin/subscriptions/packages", body, ownerToken)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var pkg subscriptionPackage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &pkg))
	require.NotEmpty(t, pkg.ID)
	require.Equal(t, slug, pkg.Slug)
	require.Contains(t, pkg.PublicURL, "/api/v1/public/packages/"+slug)
	return pkg
}

func TestSubscriptionPackagePublicVisibilityAndManualGrant(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "subscriptions-owner@example.com")
	registerAndLogin(t, s, "subscriptions-member@example.com")
	member, ok := findUser(listAdminUsers(t, s, owner), "subscriptions-member@example.com")
	require.True(t, ok)

	draft := createSubscriptionPackage(t, s, owner, "draft-pro", false)
	rec := do(s, http.MethodGet, "/api/v1/public/packages/"+draft.Slug, "", "")
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())

	published := createSubscriptionPackage(t, s, owner, "published-pro", true)
	rec = do(s, http.MethodGet, "/api/v1/public/packages/"+published.Slug, "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = adminCall(t, s, http.MethodPost, "/admin/subscriptions/grant", `{"user_id":"`+member.ID+`","package_id":"`+published.ID+`"}`, owner)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var sub userSubscription
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sub))
	require.Equal(t, member.ID, sub.UserID)
	require.Equal(t, published.ID, sub.PackageID)
	require.Equal(t, "role-member-default", sub.RoleID)
	require.Equal(t, "active", sub.Status)

	rolesRec := adminCall(t, s, http.MethodGet, "/admin/users/"+member.ID+"/roles", "", owner)
	require.Equal(t, http.StatusOK, rolesRec.Code, rolesRec.Body.String())
	var roles struct {
		RoleIDs []string `json:"role_ids"`
	}
	require.NoError(t, json.Unmarshal(rolesRec.Body.Bytes(), &roles))
	require.Contains(t, roles.RoleIDs, "role-member-default")
}

func TestSubscriptionPackageValidation(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "subscriptions-validation@example.com")

	rec := adminCall(t, s, http.MethodPost, "/admin/subscriptions/packages", `{"slug":"Bad Slug","name":"Bad","role_id":"role-member-default","price":1,"currency":"USD","access_days":30}`, owner)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())

	rec = adminCall(t, s, http.MethodPost, "/admin/subscriptions/packages", `{"slug":"missing-role","name":"Bad","role_id":"missing","price":1,"currency":"USD","access_days":30}`, owner)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())

	rec = adminCall(t, s, http.MethodPost, "/admin/subscriptions/packages", `{"slug":"bad-price","name":"Bad","role_id":"role-member-default","price":-1,"currency":"USD","access_days":30}`, owner)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
}

func boolJSON(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
