package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/store"
)

func TestReviewPageAndProjectAPI(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	server := httptest.NewServer(New(service.New(db)).Handler())
	defer server.Close()

	page, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatalf("get review page: %v", err)
	}
	pageBody, err := io.ReadAll(page.Body)
	page.Body.Close()
	if err != nil {
		t.Fatalf("read review page: %v", err)
	}
	if page.StatusCode != http.StatusOK || !strings.Contains(string(pageBody), "触觉图形纹理语义可达性复核") {
		t.Fatalf("unexpected review page: status=%d body=%q", page.StatusCode, string(pageBody))
	}
	empty, err := http.Get(server.URL + "/api/projects")
	if err != nil {
		t.Fatalf("list empty projects: %v", err)
	}
	emptyBody, err := io.ReadAll(empty.Body)
	empty.Body.Close()
	if err != nil || string(emptyBody) != "[]\n" {
		t.Fatalf("empty project response=%q err=%v, want []", string(emptyBody), err)
	}

	request, err := http.NewRequest(http.MethodPost, server.URL+"/api/projects", strings.NewReader(`{"name":"网页复核","description":"路由闭环"}`))
	if err != nil {
		t.Fatalf("build create request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create project status=%d", response.StatusCode)
	}

	projects, err := http.Get(server.URL + "/api/projects")
	if err != nil {
		t.Fatalf("list projects: %v", err)
	}
	projects.Body.Close()
	if projects.StatusCode != http.StatusOK {
		t.Fatalf("list projects status=%d", projects.StatusCode)
	}
}

// TestResolveMissingConflictPreserves404 verifies that resolving a
// non-existent conflict keeps HTTP 404 Not Found all the way to the client:
// the store layer wraps model.ErrNotFound (with %w), the service layer
// re-wraps it (with %w) instead of flattening it into a generic message, and
// the HTTP layer maps ErrNotFound to 404 rather than 400.
func TestResolveMissingConflictPreserves404(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "http404.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	server := httptest.NewServer(New(service.New(db)).Handler())
	defer server.Close()

	req, err := http.NewRequest(http.MethodPost, server.URL+"/api/conflicts/999999/resolve", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("build resolve request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("resolve missing conflict: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 404 for missing conflict, got status=%d body=%q", resp.StatusCode, string(body))
	}
}
