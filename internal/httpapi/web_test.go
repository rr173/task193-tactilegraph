package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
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

// TestEmptyCollectionsReturnArray 验证空集合的 JSON 响应统一为 [] 而非 null。
// 覆盖全部集合接口，确保前端无需区分 null 与 []。
func TestEmptyCollectionsReturnArray(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	server := httptest.NewServer(New(service.New(db)).Handler())
	defer server.Close()

	// 先创建一个空项目，作为按项目查询的载体。
	createReq, err := http.NewRequest(http.MethodPost, server.URL+"/api/projects", strings.NewReader(`{"name":"空项目","description":""}`))
	if err != nil {
		t.Fatalf("build create request: %v", err)
	}
	createReq.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read create response: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create project status=%d body=%q", resp.StatusCode, string(body))
	}
	var p struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatalf("parse project: %v body=%q", err, string(body))
	}

	cases := []struct {
		name string
		path string
	}{
		{"regions", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/regions"},
		{"textures", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/textures"},
		{"lines", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/lines"},
		{"labels", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/labels"},
		{"legends", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/legends"},
		{"checks", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/checks"},
		{"conflicts", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/conflicts"},
		{"reports", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/reports"},
		{"packages", "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/packages"},
	}
	for _, c := range cases {
		res, err := http.Get(server.URL + c.path)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		b, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatalf("%s: read body: %v", c.name, err)
		}
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: status=%d body=%q", c.name, res.StatusCode, string(b))
		}
		if got := strings.TrimSpace(string(b)); got != "[]" {
			t.Fatalf("%s: response=%q, want []", c.name, got)
		}
	}

	// 决定列表（按报告）也须返回 []：生成一个报告后查询其决定列表。
	reportRes, err := http.Post(server.URL+"/api/projects/"+strconv.FormatInt(p.ID, 10)+"/reports", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}
	reportBody, err := io.ReadAll(reportRes.Body)
	reportRes.Body.Close()
	if err != nil {
		t.Fatalf("generate report: read body: %v", err)
	}
	if reportRes.StatusCode != http.StatusCreated {
		t.Fatalf("generate report: status=%d body=%q", reportRes.StatusCode, string(reportBody))
	}
	var rep struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(reportBody, &rep); err != nil {
		t.Fatalf("parse report: %v body=%q", err, string(reportBody))
	}
	decRes, err := http.Get(server.URL + "/api/reports/" + strconv.FormatInt(rep.ID, 10) + "/decisions")
	if err != nil {
		t.Fatalf("list decisions: %v", err)
	}
	decBody, err := io.ReadAll(decRes.Body)
	decRes.Body.Close()
	if err != nil {
		t.Fatalf("list decisions: read body: %v", err)
	}
	if decRes.StatusCode != http.StatusOK {
		t.Fatalf("list decisions: status=%d body=%q", decRes.StatusCode, string(decBody))
	}
	if got := strings.TrimSpace(string(decBody)); got != "[]" {
		t.Fatalf("decisions: response=%q, want []", got)
	}
}
