package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGlobalSearchBuildsExpectedRequest(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/syftpp/cli/global_search"; got != want {
			t.Fatalf("path = %q, want %q", got, want)
		}
		if got, want := r.Header.Get("Authorization"), "Bearer test-key"; got != want {
			t.Fatalf("authorization = %q, want %q", got, want)
		}
		q := r.URL.Query()
		if got, want := q.Get("q"), "AI News"; got != want {
			t.Fatalf("q = %q, want %q", got, want)
		}
		if got, want := q.Get("limit"), "20"; got != want {
			t.Fatalf("limit = %q, want %q", got, want)
		}
		if got, want := q.Get("rerank"), "5"; got != want {
			t.Fatalf("rerank = %q, want %q", got, want)
		}
		if got, want := q.Get("recent_days"), "3"; got != want {
			t.Fatalf("recent_days = %q, want %q", got, want)
		}
		if got, want := q.Get("return_rich"), "true"; got != want {
			t.Fatalf("return_rich = %q, want %q", got, want)
		}

		_ = json.NewEncoder(w).Encode(SearchData{
			Items: []Story{{
				StoryID:            1,
				Title:              "story",
				CreatedAt:          "2026-01-01T00:00:00Z",
				PublishDate:        "2026-01-01",
				PublishDatetimeUTC: "2026-01-01T00:00:00Z",
			}},
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	resp, err := c.GlobalSearch(context.Background(), "test-key", "AI News", 20, 5, 3, true)
	if err != nil {
		t.Fatalf("GlobalSearch returned error: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].StoryID != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if got, want := resp.Items[0].PublishDate, "2026-01-01"; got != want {
		t.Fatalf("publish_date = %q, want %q", got, want)
	}
	if got, want := resp.Items[0].PublishDatetimeUTC, "2026-01-01T00:00:00Z"; got != want {
		t.Fatalf("publish_datetime_utc = %q, want %q", got, want)
	}
}

func TestSearchBuildsExpectedRequest(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/syftpp/cli/search"; got != want {
			t.Fatalf("path = %q, want %q", got, want)
		}
		if got, want := r.Header.Get("Authorization"), "Bearer test-key"; got != want {
			t.Fatalf("authorization = %q, want %q", got, want)
		}
		q := r.URL.Query()
		if got, want := q.Get("q"), "AI News"; got != want {
			t.Fatalf("q = %q, want %q", got, want)
		}
		if got, want := q.Get("limit"), "20"; got != want {
			t.Fatalf("limit = %q, want %q", got, want)
		}
		if got, want := q.Get("rerank"), "7"; got != want {
			t.Fatalf("rerank = %q, want %q", got, want)
		}
		if got, want := q.Get("recent_days"), "14"; got != want {
			t.Fatalf("recent_days = %q, want %q", got, want)
		}
		if got, want := q.Get("return_rich"), "true"; got != want {
			t.Fatalf("return_rich = %q, want %q", got, want)
		}

		_ = json.NewEncoder(w).Encode(SearchData{
			Items: []Story{{
				StoryID:            1,
				Title:              "story",
				CreatedAt:          "2026-01-01T00:00:00Z",
				PublishDate:        "2026-01-01",
				PublishDatetimeUTC: "2026-01-01T00:00:00Z",
			}},
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	resp, err := c.Search(context.Background(), "test-key", "AI News", 20, 7, 14, true)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].StoryID != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestTopBuildsExpectedRequest(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/syftpp/cli/top"; got != want {
			t.Fatalf("path = %q, want %q", got, want)
		}
		q := r.URL.Query()
		if got, want := q.Get("topic_id"), "1234"; got != want {
			t.Fatalf("topic_id = %q, want %q", got, want)
		}
		if got, want := q.Get("limit"), "100"; got != want {
			t.Fatalf("limit = %q, want %q", got, want)
		}
		if got, want := q.Get("page"), "2"; got != want {
			t.Fatalf("page = %q, want %q", got, want)
		}
		if got, want := q.Get("recent_days"), "7"; got != want {
			t.Fatalf("recent_days = %q, want %q", got, want)
		}
		if got, want := q.Get("return_rich"), "true"; got != want {
			t.Fatalf("return_rich = %q, want %q", got, want)
		}

		_ = json.NewEncoder(w).Encode(TopData{
			Items: []TopStory{{
				StoryID:            11,
				Title:              "story",
				CreatedAt:          "2026-01-01T00:00:00Z",
				PublishDate:        "2026-01-01",
				PublishDatetimeUTC: "2026-01-01T00:00:00Z",
				Score:              8.1,
			}},
			Page:    2,
			HasMore: true,
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	resp, err := c.Top(context.Background(), "test-key", 1234, 100, 2, 7, true)
	if err != nil {
		t.Fatalf("Top returned error: %v", err)
	}
	if got, want := resp.Page, 2; got != want {
		t.Fatalf("page = %d, want %d", got, want)
	}
	if !resp.HasMore {
		t.Fatalf("has_more = false, want true")
	}
	if len(resp.Items) != 1 || resp.Items[0].StoryID != 11 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if got, want := resp.Items[0].PublishDate, "2026-01-01"; got != want {
		t.Fatalf("publish_date = %q, want %q", got, want)
	}
	if got, want := resp.Items[0].PublishDatetimeUTC, "2026-01-01T00:00:00Z"; got != want {
		t.Fatalf("publish_datetime_utc = %q, want %q", got, want)
	}
}

func TestStatusDecodesPlan(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/syftpp/cli/status"; got != want {
			t.Fatalf("path = %q, want %q", got, want)
		}
		if got, want := r.Header.Get("Authorization"), "Bearer test-key"; got != want {
			t.Fatalf("authorization = %q, want %q", got, want)
		}

		_ = json.NewEncoder(w).Encode(StatusData{
			User:      "Jack",
			UserID:    11111,
			Plan:      "plus",
			LoggedIn:  true,
			ExpiredAt: "2026-01-01",
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	resp, err := c.Status(context.Background(), "test-key")
	if err != nil {
		t.Fatalf("Status returned error: %v", err)
	}
	if got, want := resp.Plan, "plus"; got != want {
		t.Fatalf("plan = %q, want %q", got, want)
	}
	if !resp.LoggedIn {
		t.Fatal("logged_in = false, want true")
	}
}

func TestDoJSONFormatsCodeOnlyError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":106}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	_, err := c.GlobalSearch(context.Background(), "test-key", "AI News", 10, 0, 3, false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if got, want := err.Error(), "http 400: Invalid input (code 106)"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}

func TestDoJSONFormatsDetailError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"detail":"Not supported for free account"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	_, err := c.GlobalSearch(context.Background(), "test-key", "AI News", 10, 0, 3, false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if got, want := err.Error(), "http 400: Not supported for free account"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
