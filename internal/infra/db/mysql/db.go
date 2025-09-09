package mysql

import (
    "database/sql"
    "fmt"
    "os"
    "path/filepath"
    "strings"

    _ "github.com/go-sql-driver/mysql"
    "socialgame/pkg/config"
)

func NewDB(cfg *config.Config) (*sql.DB, error) {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&multiStatements=true&charset=utf8mb4,utf8",
        cfg.MySQLUser, cfg.MySQLPassword, cfg.MySQLHost, cfg.MySQLPort, cfg.MySQLDB)
    return sql.Open("mysql", dsn)
}

// RunMigrations executes all .sql files in dir in lexical order.
func RunMigrations(db *sql.DB, dir string) error {
    entries, err := os.ReadDir(dir)
    if err != nil {
        if os.IsNotExist(err) {
            return nil
        }
        return err
    }
    for _, e := range entries {
        if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
            continue
        }
        path := filepath.Join(dir, e.Name())
        b, err := os.ReadFile(path)
        if err != nil {
            return err
        }
        if _, err := db.Exec(string(b)); err != nil {
            // include filename in error
            return fmt.Errorf("migration %s failed: %w", e.Name(), err)
        }
    }
    return nil
}
