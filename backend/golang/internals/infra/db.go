package infra

import (
	"context"
	"database/sql"
	"fmt"
	
	"go_fullstack/internals/models"
	"github.com/uptrace/bun/extra/bundebug"
	"github.com/uptrace/bun"

	"github.com/uptrace/bun/extra/bunotel"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

 

var Db *bun.DB
func InitDB() (*bun.DB) {
	dsn := "postgres://postgres:@localhost:5432/test?sslmode=disable"
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))

    Db = bun.NewDB(sqldb, pgdialect.New())
	Db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithVerbose(true),
		bundebug.FromEnv("BUNDEBUG"),
		
	))
	Db.AddQueryHook(bunotel.NewQueryHook(bunotel.WithDBName("mydb")))
	modelsToCreate := []interface{}{
		(*models.Card)(nil),
		(*models.Review)(nil),
		(*models.Quotes)(nil),
		(*models.Skins)(nil),
		(*models.User)(nil),
		(*models.UserCards)(nil),
		(*models.Session)(nil),
		(*models.Todo)(nil),
	}

	for _, model := range modelsToCreate {
		_, err := Db.NewCreateTable().Model(model).Exec(context.Background())
		if err != nil {
			fmt.Println("InitDB:tableLoop-output", err)
		}
	}

	insertCard()
	insertReview()
    

    return Db
}

 

