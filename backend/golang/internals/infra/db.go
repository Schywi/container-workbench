package infra

import (
	"context"
	"database/sql"
	"log"
	
	
	"github.com/uptrace/bun/extra/bundebug"
	"github.com/uptrace/bun/extra/bunotel"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun"
	 
	
	"go_fullstack/internals/models"
	"github.com/redis/go-redis/v9"
)

 

var Db *bun.DB
var Redis *redis.Client
 
func InitRedis(url string) {
	Redis = redis.NewClient(&redis.Options{
		Addr: url,
	})
    
}
func SetupDB(dsn string) *bun.DB {
	// password just for test purposes
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))

    Db = bun.NewDB(sqldb, pgdialect.New())
	Db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithVerbose(true),
		bundebug.FromEnv("BUNDEBUG"),
		
	))
	Db.AddQueryHook(bunotel.NewQueryHook(bunotel.WithDBName("mydb")))
	return Db
}
func InitDB(dsn string) (*bun.DB) {
	
	//dsn := "postgres://postgres:@localhost:5432/test?sslmode=disable"
	SetupDB(dsn)
	
	ctx := context.Background()
	err := Db.ResetModel(ctx, 
		(*models.Review)(nil), 
		(*models.Review)(nil),
		(*models.Quotes)(nil),
		(*models.Skins)(nil),
		(*models.UserCards)(nil),
		(*models.Session)(nil),
		(*models.Todo)(nil),
		(*models.User)(nil),
		(*models.Card)(nil),
	)
	Db.RegisterModel((*models.UserCards)(nil))
	if err != nil {
		log.Printf("Error creating tables: %v", err)
	} 
	// for test Purposes
	insertCard()
	insertReview()
	insertUserCards()
	
    return Db
}

 

