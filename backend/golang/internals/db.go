package internals

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/uptrace/bun/extra/bundebug"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)


var db *bun.DB
func InitDB() (*bun.DB, error) {
    sqldb, err := sql.Open(sqliteshim.ShimName, "file::memory:?cache=shared")
    if err != nil {
        return nil ,fmt.Errorf("failed to open SQLite database: %w", err)
    }

    db = bun.NewDB(sqldb, sqlitedialect.New())
	db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithVerbose(true),
		bundebug.FromEnv("BUNDEBUG"),
	))
    // Optional: create a sample table for demonstration purposes
    _, err = db.NewCreateTable().Model((*Todo)(nil)).Exec(context.Background())
    if err != nil {
        return nil , fmt.Errorf("failed to create table: %w", err)
    }

    return db, err
}

func InsertTodo(description string) (*Todo, error) {
	log.Print("InsertTodo-input", description)
	// sqlite do not have autoincrement support
    todo := &Todo{Description: description, Id: rand.Int64()}
    res, err := db.NewInsert().Model(todo).Exec(context.Background())
	log.Print("InsertTodo-dbRes", res)
    if err != nil {
        return nil, fmt.Errorf("failed to insert todo: %w", err)
    }
	log.Print("InsertTodo-output", todo)
    return todo, nil
}

func GetTodo() ([]Todo, error) {
	todos := make([]Todo, 0)
    log.Print("GetTodo-input ", todos)
	res := db.NewSelect().Model(&todos).Scan(context.Background(), &todos)
	// .Exec()
	log.Print("GetTodoo-dbRes ", res)
	log.Print("GetTodo-output ", todos)
    return todos, nil
}

