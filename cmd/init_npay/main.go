package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	host := env("MYSQL_HOST", "192.168.0.107")
	port := env("MYSQL_PORT", "3306")
	user := env("MYSQL_USER", "root")
	pass := env("MYSQL_PASSWORD", "yhq123")

	root := filepath.Join("sql")
	files := []string{"npay-schema.sql", "npay-data.sql"}

	for _, name := range files {
		path := filepath.Join(root, name)
		if err := execSQLFile(host, port, user, pass, path); err != nil {
			log.Fatalf("exec %s: %v", name, err)
		}
		fmt.Printf("✓ executed %s\n", name)
	}
	fmt.Println("npay database initialized")
}

func execSQLFile(host, port, user, pass, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&multiStatements=true&parseTime=True&loc=Local", user, pass, host, port)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return err
	}
	sqlText := stripComments(string(content))
	_, err = db.Exec(sqlText)
	return err
}

func stripComments(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

var _ io.Closer = (*sql.DB)(nil)
