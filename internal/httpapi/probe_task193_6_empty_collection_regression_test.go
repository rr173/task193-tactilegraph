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

func TestBug06_EmptyCollectionAPIsReturnArrays(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug06.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := service.New(db)
	server := httptest.NewServer(New(app).Handler())
	defer server.Close()
	emptyProjects, err := http.Get(server.URL + "/api/projects")
	if err != nil {
		t.Fatalf("GET /api/projects: %v", err)
	}
	emptyBody, readErr := io.ReadAll(emptyProjects.Body)
	emptyProjects.Body.Close()
	if readErr != nil {
		t.Fatalf("read empty projects: %v", readErr)
	}
	if strings.TrimSpace(string(emptyBody)) != "[]" {
		t.Errorf("empty projects body=%q, want []", string(emptyBody))
	}
	project, err := app.Graph.CreateProject("空集合", "数组响应")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	paths := []string{"/api/projects/" + stringID(project.ID) + "/regions", "/api/projects/" + stringID(project.ID) + "/checks"}
	for _, path := range paths {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, readErr := io.ReadAll(response.Body)
		response.Body.Close()
		if readErr != nil {
			t.Fatalf("read %s: %v", path, readErr)
		}
		if response.StatusCode != http.StatusOK || strings.TrimSpace(string(body)) != "[]" {
			t.Errorf("GET %s returned status=%d body=%q, want []", path, response.StatusCode, string(body))
		}
	}
}

func stringID(id int64) string {
	if id == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	for id > 0 {
		buf = append([]byte{byte('0' + id%10)}, buf...)
		id /= 10
	}
	return string(buf)
}
