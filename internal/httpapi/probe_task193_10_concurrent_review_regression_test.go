package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	"task193-tactilegraph/internal/httpapi"
	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/store"
)

func TestBug10_ConcurrentReviewDecisionsDoNotShareMutableState(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug10.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := service.New(db)
	project, err := app.Graph.CreateProject("复核图", "并发决定")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	texture, err := app.Element.AddTexture(project.ID, "点纹", "dots", "水体")
	if err != nil {
		t.Fatalf("add texture: %v", err)
	}
	report, err := app.Report.Generate(project.ID)
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}
	server := httptest.NewServer(httpapi.New(app).Handler())
	defer server.Close()
	body, _ := json.Marshal(map[string]any{
		"element_id": texture.ID,
		"decision":   "accept",
		"comment":    "并发复核",
	})
	start := make(chan struct{})
	responses := make(chan int, 40)
	var group sync.WaitGroup
	for i := 0; i < 40; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			resp, err := http.Post(server.URL+"/api/reports/"+itoa(report.ID)+"/decide", "application/json", bytes.NewReader(body))
			if err != nil {
				responses <- 0
				return
			}
			responses <- resp.StatusCode
			resp.Body.Close()
		}()
	}
	close(start)
	group.Wait()
	close(responses)
	for status := range responses {
		if status != http.StatusCreated {
			t.Errorf("decision status=%d, want %d", status, http.StatusCreated)
		}
	}
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	for v > 0 {
		buf = append([]byte{byte('0' + v%10)}, buf...)
		v /= 10
	}
	return string(buf)
}
