package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"

	"google-profile-open/internal/config"
)

func main() {
	dir := flag.String("dir", "migrations", "migration directory")
	flag.Parse()

	cfg, err := config.Load()
	must(err)

	driverName := mapDriver(cfg.DatabaseDriver)
	db, err := sql.Open(driverName, cfg.BuildDSN())
	must(err)
	defer db.Close()

	entries, err := os.ReadDir(*dir)
	must(err)

	files := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		files = append(files, filepath.Join(*dir, entry.Name()))
	}
	sort.Strings(files)

	for _, f := range files {
		content, err := os.ReadFile(f)
		must(err)
		if strings.TrimSpace(string(content)) == "" {
			continue
		}
		_, err = db.Exec(string(content))
		must(err)
		fmt.Println("applied", f)
	}
}

func mapDriver(driver string) string {
	if driver == "mysql" {
		return "mysql"
	}
	return "postgres"
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
