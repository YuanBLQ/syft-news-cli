package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLatestVersion(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"0.0.6"}`))
	}))
	defer srv.Close()

	checker := &Checker{
		LatestVersionURL: srv.URL,
		HTTPClient:       &http.Client{Timeout: 2 * time.Second},
	}
	got, err := checker.LatestVersion(context.Background())
	if err != nil {
		t.Fatalf("LatestVersion returned error: %v", err)
	}
	if want := "0.0.6"; got != want {
		t.Fatalf("version = %q, want %q", got, want)
	}
}

func TestIsNewerVersion(t *testing.T) {
	t.Parallel()

	cases := []struct {
		latest  string
		current string
		want    bool
	}{
		{latest: "0.0.6", current: "0.0.5", want: true},
		{latest: "v0.1.0", current: "0.0.9", want: true},
		{latest: "0.0.5", current: "0.0.5", want: false},
		{latest: "0.0.4", current: "0.0.5", want: false},
	}

	for _, tc := range cases {
		if got := IsNewerVersion(tc.latest, tc.current); got != tc.want {
			t.Fatalf("IsNewerVersion(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestShouldCheck(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC)
	if !ShouldCheck(now, time.Time{}, 24*time.Hour) {
		t.Fatal("ShouldCheck should return true for zero checkedAt")
	}
	if ShouldCheck(now, now.Add(-23*time.Hour), 24*time.Hour) {
		t.Fatal("ShouldCheck should return false inside interval")
	}
	if !ShouldCheck(now, now.Add(-24*time.Hour), 24*time.Hour) {
		t.Fatal("ShouldCheck should return true at interval boundary")
	}
}
