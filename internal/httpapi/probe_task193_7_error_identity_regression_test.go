package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/store"
)

func TestBug07_MissingConflictRemainsNotFoundAcrossHTTP(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug07.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	server := httptest.NewServer(New(service.New(db)).Handler())
	defer server.Close()
	response, err := http.Post(server.URL+"/api/conflicts/999/resolve", "application/json", nil)
	if err != nil {
		t.Fatalf("resolve missing conflict: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing conflict status=%d, want %d", response.StatusCode, http.StatusNotFound)
	}
}
