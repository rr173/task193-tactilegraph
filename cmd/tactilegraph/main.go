// Command tactilegraph 是触觉图形纹理语义可达性复核台的入口。
// 用法：
//
//	tactilegraph --addr :8080 --db tactilegraph.db   # 启动 HTTP 服务
//	tactilegraph --smoke-test [--db smoke.db]        # 端到端自检（Docker CMD 判据）
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"task193-tactilegraph/internal/httpapi"
	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/smoke"
	"task193-tactilegraph/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dbPath := flag.String("db", "tactilegraph.db", "SQLite database path")
	smokeMode := flag.Bool("smoke-test", false, "run end-to-end smoke test and exit")
	flag.Parse()

	if *smokeMode {
		smoke.Main([]string{*dbPath})
		return
	}

	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	app := service.New(db)
	srv := httpapi.New(app)

	log.Printf("触觉图形纹理语义可达性复核台 listening on %s (db=%s)", *addr, *dbPath)
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatalf("serve: %v", err)
		os.Exit(1)
	}
}
