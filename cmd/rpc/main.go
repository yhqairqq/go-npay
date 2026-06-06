// Deprecated: User Kitex + RocketMQ demo 已合并到 cmd/server。
// 请使用: go run ./cmd/server
// UserService RPC 默认监听 USER_RPC_ADDR (:8889)
package main

import (
	"log"
	"os"
)

func main() {
	log.Println("DEPRECATED: cmd/rpc 已废弃，请改用 cmd/server")
	log.Println("  go run ./cmd/server")
	log.Println("  NpayService -> RPC_ADDR (:8888)")
	log.Println("  UserService -> USER_RPC_ADDR (:8889)")
	os.Exit(1)
}
