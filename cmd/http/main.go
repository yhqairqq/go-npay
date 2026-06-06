// Deprecated: User HTTP 代理已合并到 cmd/server 的 /api/demo/users。
package main

import (
	"log"
	"os"
)

func main() {
	log.Println("DEPRECATED: cmd/http 已废弃，请改用 cmd/server")
	log.Println("  go run ./cmd/server")
	log.Println("  GET/POST http://localhost:8080/api/demo/users")
	os.Exit(1)
}
