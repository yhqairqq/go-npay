package main

import (
	"database/sql"
	"fmt"
	"log"

	"gowork/internal/config"
	"gowork/pkg/db"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg := config.Load()

	adminDSN := "root:yhq123@tcp(192.168.0.107:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	sqlDB, err := sql.Open("mysql", adminDSN)
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("ping mysql: %v", err)
	}

	const createDB = `CREATE DATABASE IF NOT EXISTS gowork CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci`
	if _, err := sqlDB.Exec(createDB); err != nil {
		log.Fatalf("create database: %v", err)
	}
	fmt.Println("✓ database gowork created")

	gormDB, err := db.NewMySQL(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("connect gowork: %v", err)
	}

	sqlConn, err := gormDB.DB()
	if err != nil {
		log.Fatalf("get sql db: %v", err)
	}
	defer sqlConn.Close()

	var tables []string
	if err := gormDB.Raw("SHOW TABLES").Scan(&tables).Error; err != nil {
		log.Fatalf("show tables: %v", err)
	}

	fmt.Println("✓ tables migrated:")
	for _, t := range tables {
		fmt.Printf("  - %s\n", t)
	}
}
