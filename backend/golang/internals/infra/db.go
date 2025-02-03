package infra

import (
	"context"
	"database/sql"
	"log"
	
	
	"github.com/uptrace/bun/extra/bundebug"
//	"github.com/uptrace/bun/extra/bunotel"
	//"github.com/uptrace/bun/dialect/pgdialect"
	//"github.com/uptrace/bun/driver/pgdriver"
//	"github.com/jackc/pgx/v5/stdlib"
//	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/uptrace/bun"
	 
	
	"go_fullstack/internals/models"
	"github.com/uptrace/bun/driver/sqliteshim"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	
)

 




/*
func SetupDB(dsn string) *bun.DB {
	// password just for test purposes
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}
	//config.PreferSimpleProtocol = true
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		panic(err)
	}
	
	sqldb := stdlib.OpenDBFromPool(pool)
	sqldb.Ping()
	//sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	sqldb.Query("SELECT * FROM reviews")
    Db = bun.NewDB(sqldb, pgdialect.New())
	Db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithVerbose(true),
		bundebug.FromEnv("BUNDEBUG"),
		
	))
	Db.AddQueryHook(bunotel.NewQueryHook(bunotel.WithDBName("mydb")))
	return Db
}
*/
 

var Db *bun.DB


// SetupSQLite initializes a SQLite database connection
func SetupSQLite() *bun.DB {
	sqldb, err := sql.Open(sqliteshim.ShimName, "file::memory:?cache=shared")
	if err != nil {
		panic(err)
	}

	db := bun.NewDB(sqldb, sqlitedialect.New())
	db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithVerbose(true),
		bundebug.FromEnv("BUNDEBUG"),
	))
	return db
}

func InitDB() (*bun.DB) {
	// dsn string
	//"postgres://postgres:@localhost:5432/test?sslmode=disable"
	Db = SetupSQLite()
	
	ctx := context.Background()
	err := Db.ResetModel(ctx, 
		(*models.Review)(nil), 
		(*models.Reward)(nil),
		(*models.Quotes)(nil),
		(*models.Skins)(nil),
		(*models.UserCards)(nil),
		(*models.UserMission)(nil),
		(*models.Mission)(nil),
		(*models.MissionReward)(nil),
		(*models.Session)(nil),
		(*models.SessionRewards)(nil),
		(*models.ContainerAvailability)(nil),
		(*models.ContainerSessions)(nil),
		(*models.Todo)(nil),
		(*models.User)(nil),
		(*models.Card)(nil),
	)
	

	//Db.RegisterModel((*models.MissionReward)(nil))
	if err != nil {
		panic(err)
	}

	
	if err != nil {
		log.Printf("Error creating tables: %v", err)
	} 
	// for test Purposes
	// insertCard()
	 //insertReview()
	 //insertUserCardsAndMission()
	 //insertMissionAndReward()
	
    return Db
}

 

