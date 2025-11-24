package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mygo/internal/config"
	"mygo/pkg/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	db, err := database.Connect(cfg.DatabaseDriver, cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	scriptPath := filepath.Join("db", "migrations", "mysql", "001_init.sql")
	file, err := os.Open(scriptPath)
	if err != nil {
		panic(fmt.Errorf("open migration: %w", err))
	}
	defer file.Close()

	var builder strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		builder.WriteString(scanner.Text())
		builder.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	statements := strings.Split(builder.String(), ";")
	for _, stmt := range statements {
		sql := strings.TrimSpace(stmt)
		if sql == "" {
			continue
		}

		if strings.Contains(sql, "CREATE INDEX IF NOT EXISTS") {
			sql = strings.Replace(sql, "CREATE INDEX IF NOT EXISTS", "CREATE INDEX", 1)
		}

		if _, err := db.Exec(sql); err != nil {
			msg := err.Error()
			if strings.Contains(msg, "Error 1061") {
				continue
			}
			panic(fmt.Errorf("exec %q: %w", sql, err))
		}
	}

	fmt.Println("migrations applied successfully")
}
