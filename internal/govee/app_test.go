package govee

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The header set Govee Home 7.7.20 builds next to its login path. Verified
// against the decrypted iOS binary and against live authenticated calls.
func TestNewAppSendsVerifiedIdentityHeaders(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"message":"Success","data":{}}`))
	}))
	defer srv.Close()

	app := NewApp(srv.URL, "tok", DefaultAppVersion, AppHeaders{
		ClientID: "5980fe7401ec472296e6e0e68d90e3d2",
		Language: "en",
		Country:  "US",
		TimeZone: "America/New_York",
	})
	if _, err := app.Do(t.Context(), http.MethodGet, "/bff-app/v1/device/list", nil, nil); err != nil {
		t.Fatalf("Do returned %v", err)
	}

	want := map[string]string{
		"clientType":      "1",
		"appVersion":      "7.7.20",
		"clientId":        "5980fe7401ec472296e6e0e68d90e3d2",
		"envId":           "0",
		"iotVersion":      "6",
		"sysVersion":      DefaultSysVersion,
		"Accept-Language": "en",
		"country":         "US",
		"timezone":        "America/New_York",
		"Authorization":   "Bearer tok",
	}
	for name, expected := range want {
		if got.Get(name) != expected {
			t.Errorf("header %q = %q, want %q", name, got.Get(name), expected)
		}
	}
	// The iOS app sends neither of these. The old client sent a timestamp
	// captured once at construction, which went stale for the process life.
	for _, gone := range []string{"language", "timestamp"} {
		if got.Get(gone) != "" {
			t.Errorf("header %q = %q, want it absent", gone, got.Get(gone))
		}
	}
}

func TestRefreshReturnsRotatedTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"message":"Success","data":{"token":"new","refreshToken":"rotated","tokenExpireTime":1796073640}}`))
	}))
	defer srv.Close()

	app := NewApp(srv.URL, "tok", DefaultAppVersion, AppHeaders{})
	session, err := app.Refresh(t.Context(), "old")
	if err != nil {
		t.Fatalf("Refresh returned %v", err)
	}
	if session.Token != "new" || session.RefreshToken != "rotated" {
		t.Fatalf("got token %q refresh %q, want new/rotated", session.Token, session.RefreshToken)
	}
	if session.TokenExpireTime != 1796073640 {
		t.Errorf("TokenExpireTime = %d, want 1796073640", session.TokenExpireTime)
	}
}

// Govee answers a consumed refresh token with a generic 500 that names neither
// the token nor the cause, so it must map to the actionable sentinel.
func TestRefreshMapsStaleTokenToSentinel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":500,"message":"service is busy please try again later"}`))
	}))
	defer srv.Close()

	app := NewApp(srv.URL, "tok", DefaultAppVersion, AppHeaders{})
	_, err := app.Refresh(t.Context(), "consumed")
	if !errors.Is(err, ErrStaleRefreshToken) {
		t.Fatalf("Refresh error = %v, want ErrStaleRefreshToken", err)
	}
}

// A 500 with different text is a real server fault, not a token problem, so it
// must keep its own meaning instead of being folded into the stale-token case.
func TestRefreshLeavesOtherServerFaultsAlone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":500,"message":"database connection lost"}`))
	}))
	defer srv.Close()

	app := NewApp(srv.URL, "tok", DefaultAppVersion, AppHeaders{})
	_, err := app.Refresh(t.Context(), "rt")
	if err == nil {
		t.Fatal("Refresh accepted a 500 response")
	}
	if errors.Is(err, ErrStaleRefreshToken) {
		t.Fatalf("Refresh mislabelled a server fault as a stale token: %v", err)
	}
}

func TestRefreshRejectsResponseWithoutRotatedToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"message":"Success","data":{"token":"new"}}`))
	}))
	defer srv.Close()

	app := NewApp(srv.URL, "tok", DefaultAppVersion, AppHeaders{})
	if _, err := app.Refresh(t.Context(), "rt"); err == nil {
		t.Fatal("Refresh accepted a response with no replacement refresh token")
	}
}

func TestAppVersionPadsSingleDigitPatch(t *testing.T) {
	if got := appVersion("7.7.2"); got != "7.7.20" {
		t.Errorf("appVersion(7.7.2) = %q, want 7.7.20", got)
	}
	if got := appVersion("7.7.20"); got != "7.7.20" {
		t.Errorf("appVersion(7.7.20) = %q, want 7.7.20", got)
	}
}
