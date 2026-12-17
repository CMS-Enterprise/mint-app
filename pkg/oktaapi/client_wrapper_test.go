package oktaapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/okta/okta-sdk-golang/v2/okta"
	"github.com/stretchr/testify/require"
)

func TestFetchUserInfoIncludesOktaStatus(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/users/TEST" {
			t.Errorf("unexpected Okta request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{
			"id": "00u123",
			"status": "DEPROVISIONED",
			"profile": {
				"firstName": "Test",
				"lastName": "User",
				"displayName": "Test User",
				"email": "test@example.com",
				"login": "TEST"
			}
		}`))
		if err != nil {
			t.Errorf("writing Okta response: %v", err)
		}
	}))
	defer server.Close()

	_, sdkClient, err := okta.NewClient(
		context.Background(),
		okta.WithOrgUrl(server.URL),
		okta.WithToken("test-token"),
		okta.WithHttpClientPtr(server.Client()),
	)
	require.NoError(t, err)
	client := &clientWrapper{oktaClient: sdkClient}

	userInfo, err := client.FetchUserInfo(context.Background(), "TEST")
	require.NoError(t, err)
	require.Equal(t, "DEPROVISIONED", userInfo.Status)
	require.Equal(t, "TEST", userInfo.Username)
}
