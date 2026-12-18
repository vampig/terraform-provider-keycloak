package keycloak

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/go-version"
)

func TestOrganizationGroupMembershipURL(t *testing.T) {
	for _, tc := range []struct {
		name           string
		realmId        string
		organizationId string
		groupId        string
		userId         string
		call           func(client *KeycloakClient, realmId, organizationId, groupId, userId string) error
		expectedPath   string
	}{
		{
			name:           "add user to realm-level group",
			realmId:        "my-realm",
			organizationId: "",
			groupId:        "group-id",
			userId:         "user-id",
			call: func(client *KeycloakClient, realmId, organizationId, groupId, userId string) error {
				return client.AddUserToOrganizationGroup(context.Background(), realmId, organizationId, groupId, userId)
			},
			expectedPath: "/admin/realms/my-realm/users/user-id/groups/group-id",
		},
		{
			name:           "add user to organization group",
			realmId:        "my-realm",
			organizationId: "org-id",
			groupId:        "group-id",
			userId:         "user-id",
			call: func(client *KeycloakClient, realmId, organizationId, groupId, userId string) error {
				return client.AddUserToOrganizationGroup(context.Background(), realmId, organizationId, groupId, userId)
			},
			expectedPath: "/admin/realms/my-realm/organizations/org-id/groups/group-id/members/user-id",
		},
		{
			name:           "remove user from realm-level group",
			realmId:        "my-realm",
			organizationId: "",
			groupId:        "group-id",
			userId:         "user-id",
			call: func(client *KeycloakClient, realmId, organizationId, groupId, userId string) error {
				return client.RemoveUserFromOrganizationGroup(context.Background(), realmId, organizationId, groupId, userId)
			},
			expectedPath: "/admin/realms/my-realm/users/user-id/groups/group-id",
		},
		{
			name:           "remove user from organization group",
			realmId:        "my-realm",
			organizationId: "org-id",
			groupId:        "group-id",
			userId:         "user-id",
			call: func(client *KeycloakClient, realmId, organizationId, groupId, userId string) error {
				return client.RemoveUserFromOrganizationGroup(context.Background(), realmId, organizationId, groupId, userId)
			},
			expectedPath: "/admin/realms/my-realm/organizations/org-id/groups/group-id/members/user-id",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, getPaths := urlCapturingClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte("{}"))
			})

			if err := tc.call(client, tc.realmId, tc.organizationId, tc.groupId, tc.userId); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			paths := getPaths()
			if len(paths) == 0 {
				t.Fatal("expected at least one request to be made")
			}
			if paths[len(paths)-1] != tc.expectedPath {
				t.Fatalf("expected request path %q, got %q", tc.expectedPath, paths[len(paths)-1])
			}
		})
	}
}

func TestGetUserByUsernameSearchParams(t *testing.T) {
	for _, tc := range []struct {
		name          string
		exact         bool
		max           int
		expectedQuery string
	}{
		{
			name:          "default performs a substring search",
			expectedQuery: "username=test-user",
		},
		{
			name:          "exact match enabled",
			exact:         true,
			expectedQuery: "exact=true&username=test-user",
		},
		{
			name:          "exact match with max",
			exact:         true,
			max:           1,
			expectedQuery: "exact=true&max=1&username=test-user",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var queries []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/admin/realms/my-realm/users" {
					queries = append(queries, r.URL.RawQuery)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte("[]"))
			}))
			t.Cleanup(server.Close)

			client := &KeycloakClient{
				baseUrl:             server.URL,
				httpClient:          server.Client(),
				initialLogin:        true,
				version:             version.Must(version.NewVersion("25.0.0")),
				clientCredentials:   &ClientCredentials{AccessToken: "test", TokenType: "Bearer"},
				UsernameSearchExact: tc.exact,
				UsernameSearchMax:   tc.max,
			}

			user, err := client.GetUserByUsername(context.Background(), "my-realm", "test-user")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if user != nil {
				t.Fatalf("expected no user to be returned, got %+v", user)
			}
			if len(queries) != 1 {
				t.Fatalf("expected exactly one user lookup request, got %d", len(queries))
			}
			if queries[0] != tc.expectedQuery {
				t.Fatalf("expected query %q, got %q", tc.expectedQuery, queries[0])
			}
		})
	}
}
