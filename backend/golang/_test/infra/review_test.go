package infra_test

import (
	"context"
	"database/sql"
	"go_fullstack/internals/models"
	"testing"
	"log"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)
var db *bun.DB
func setupTestDB() *bun.DB {
	dsn := "postgres://postgres:" + os.Getenv("PGPASSWORD") + "@localhost:6432/test?sslmode=require"
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	pgdriver.WithPassword("test")
	pgdriver.NewConnector(
		pgdriver.WithNetwork("tcp"),
		pgdriver.WithAddr("localhost:5437"),
		pgdriver.WithTLSConfig(&tls.Config{InsecureSkipVerify: true}),
		pgdriver.WithUser("test"),
		pgdriver.WithPassword("test"),
		pgdriver.WithDatabase("test")
	)


	db := bun.NewDB(sqldb, pgdialect.New())
	return db
}

func TestInitDB(t *testing.T) {
	log.Print("TestInitDB-input")
	db := setupTestDB()
	defer func() {
		db.Exec("DROP TABLE IF EXISTS cards")
		db.Exec("DROP TABLE IF EXISTS reviews")
		db.Exec("DROP TABLE IF EXISTS quotes")
		db.Exec("DROP TABLE IF EXISTS skins")
		db.Exec("DROP TABLE IF EXISTS users")
		db.Exec("DROP TABLE IF EXISTS user_cards")
		db.Exec("DROP TABLE IF EXISTS sessions")
		db.Exec("DROP TABLE IF EXISTS todos")
		db.Close()
	}()

	
	expectedTables := []models.Entities{
		models.CardEntity,
		models.ReviewEntity,
		models.QuotesEntity,
		models.SkinsEntity,
		models.UserEntity,
		models.UserCardsEntity,
		models.SessionEntity,
		"todos",
	}
	log.Print("TestInitDB-expectedTables",expectedTables)
	for _, table := range expectedTables {
		t.Run("Checking table: "+string(table), func(t *testing.T) {
			exists, err := tableExists(db, string(table))
			assert.NoError(t, err)
			assert.True(t, exists, "Table "+table+" should exist")
		})
	}
}

func tableExists(db *bun.DB, tableName string) (bool, error) {
	log.Print("TestInitDB-tableExists",tableName)
	var exists bool
	query := `SELECT EXISTS (
		SELECT FROM information_schema.tables 
		WHERE table_name = ?)`
	err := db.NewRaw(query, tableName).Scan(context.Background(), &exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
