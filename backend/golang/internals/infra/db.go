package infra

import (
	"context"
	"database/sql"
	"fmt"
	
	"go_fullstack/internals/models"
	"github.com/uptrace/bun/extra/bundebug"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)


var Db *bun.DB
func InitDB() (*bun.DB, error) {
    sqldb, err := sql.Open(sqliteshim.ShimName, "file::memory:?cache=shared")
    if err != nil {
        return nil ,fmt.Errorf("failed to open SQLite database: %w", err)
    }

    Db = bun.NewDB(sqldb, sqlitedialect.New())
	Db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithVerbose(true),
		bundebug.FromEnv("BUNDEBUG"),
	))
    // Optional: create a sample table for demonstration purposes
    _, err = Db.NewCreateTable().Model((*models.Todo)(nil)).Exec(context.Background())
    if err != nil {
        return nil , fmt.Errorf("failed to create table: %w", err)
    }

    return Db, err
}

 

