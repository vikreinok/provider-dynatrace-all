package entity

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLookupAuthorizationHeader(t *testing.T) {
	cases := []struct {
		name          string
		platformToken string
		apiToken      string
		expectedAuth  string
		expectErr     bool
	}{
		{
			name:          "UsesBearerWithPlatformToken",
			platformToken: "dt0s16.TEST_PLATFORM_TOKEN",
			apiToken:      "dt0c01.TEST_API_TOKEN",
			expectedAuth:  "Bearer dt0s16.TEST_PLATFORM_TOKEN",
		},
		{
			name:          "FallsBackToApiTokenWhenPlatformTokenEmpty",
			platformToken: "",
			apiToken:      "dt0c01.TEST_API_TOKEN",
			expectedAuth:  "Api-Token dt0c01.TEST_API_TOKEN",
		},
		{
			name:          "ErrorsWhenBothTokensEmpty",
			platformToken: "",
			apiToken:      "",
			expectErr:     true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var receivedAuth string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				receivedAuth = r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = fmt.Fprintln(w, `{"entities":[{"entityId":"HOST-12345","displayName":"test-host","tags":[]}]}`)
			}))
			defer server.Close()

			svc := &apiService{
				client:        server.Client(),
				envURL:        server.URL,
				platformToken: tc.platformToken,
				apiToken:      tc.apiToken,
			}

			id, _, count, err := svc.Lookup(context.Background(), "HOST", "test-host")
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if receivedAuth != tc.expectedAuth {
				t.Errorf("expected Authorization header %q, got %q", tc.expectedAuth, receivedAuth)
			}
			if id != "HOST-12345" {
				t.Errorf("expected entity ID HOST-12345, got %s", id)
			}
			if count != 1 {
				t.Errorf("expected count 1, got %d", count)
			}
		})
	}
}
