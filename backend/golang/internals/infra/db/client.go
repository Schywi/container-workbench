package db

import (
        "context"
        "database/sql"

        "github.com/uptrace/bun"
        "github.com/uptrace/bun/dialect/sqlitedialect"
        "github.com/uptrace/bun/driver/sqliteshim"
        "github.com/uptrace/bun/extra/bundebug"

        //"go_fullstack/internals/models"
)

// SQLiteDB represents a SQLite database connection.
type SQLiteDB struct {
        db *bun.DB
}

// NewSQLiteDB initializes a SQLite database connection.
func NewSQLiteDB(dsn string, debug bool) (*bun.DB, error) {
        sqldb, err := sql.Open(sqliteshim.ShimName, dsn)
        if err != nil {
                return nil, err
        }

        db := bun.NewDB(sqldb, sqlitedialect.New())

        if debug {
                db.AddQueryHook(bundebug.NewQueryHook(
                        bundebug.WithVerbose(true),
                        bundebug.FromEnv("BUNDEBUG"),
                ))
        }

        return db, nil
}

// RegisterModels registers models with the ORM. (s *SQLiteDB)
func  RegisterModels(ctx context.Context,db *bun.DB, models ...interface{}) error {
        for _, model := range models {
                err := db.ResetModel(ctx, model)
                if err != nil {
                        return err
                }
        }
        return nil
}

// GetDB returns the underlying bun.DB instance.
func (s *SQLiteDB) GetDB() *bun.DB {
        return s.db
}

 
 