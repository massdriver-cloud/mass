package instance_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/instance"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultStateFetcherUsesBasicAuth(t *testing.T) {
	const orgID = "acme"

	tests := []struct {
		name   string
		apiKey string
	}{
		{name: "personal access token", apiKey: "mds_testtoken"},
		{name: "legacy api key", apiKey: "legacykey"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("MASSDRIVER_PROFILE", "")

			var gotUser, gotPass string
			var gotOK bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUser, gotPass, gotOK = r.BasicAuth()
				if !gotOK {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				_, _ = w.Write([]byte(`{"version":4,"serial":1}`))
			}))
			defer srv.Close()

			client, err := massdriver.NewClient(
				massdriver.WithAPIKey(tc.apiKey),
				massdriver.WithOrganizationID(orgID),
				massdriver.WithBaseURL(srv.URL),
			)
			require.NoError(t, err)

			fetcher := &instance.DefaultStateFetcher{Client: client}
			state, err := fetcher.FetchState(t.Context(), srv.URL+"/state/proj-env-inst/src")
			require.NoError(t, err)

			assert.True(t, gotOK)
			assert.Equal(t, orgID, gotUser)
			assert.Equal(t, tc.apiKey, gotPass)
			assert.Equal(t, map[string]any{"version": float64(4), "serial": float64(1)}, state)
		})
	}
}
