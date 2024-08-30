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
)

 

var Db *bun.DB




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
func BuildDSN(){
	username := os.Getenv("PG_USERNAME") // From the secret
	password := os.Getenv("PG_PASSWORD") // From the secret
	host := os.Getenv("DATABASE_SERVICE_HOST") // From your service
	port := os.Getenv("PG_PORT") // From the secret
	dbname := os.Getenv("PG_DATABASE") // From the secret
	sslmode := "disable" // This could be set as an env variable if needed

	if redisHost == "" || redisPassword == "" || redisURL == "" {
		fmt.Println("One or more required environment variables are not set")
		return
	}
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
	
}
func InitDB(dsn string) (*bun.DB) {
	
	//dsn := "postgres://postgres:@localhost:5432/test?sslmode=disable"
	SetupDB(dsn)
	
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
	 insertCard()
	 insertReview()
	 insertUserCardsAndMission()
	 insertMissionAndReward()
	
    return Db
}

 

