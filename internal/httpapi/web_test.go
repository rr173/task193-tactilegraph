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
