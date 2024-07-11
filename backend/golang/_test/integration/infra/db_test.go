package infra_test

import (
	"context"
	"testing"
	"time"
	
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"

	"go_fullstack/internals/infra"
	"go_fullstack/internals/enums"
)


func TestInitDB(t *testing.T) {
	//log.Printf("TestInitDB-input")
	t.Skip()
	ctx := context.Background()
	/*
	defer func() {
		infra.Db.Exec("DROP TABLE IF EXISTS cards")
		infra.Db.Exec("DROP TABLE IF EXISTS reviews")
		infra.Db.Exec("DROP TABLE IF EXISTS quotes")
		infra.Db.Exec("DROP TABLE IF EXISTS skins")
		infra.Db.Exec("DROP TABLE IF EXISTS users")
		infra.Db.Exec("DROP TABLE IF EXISTS user_cards")
		infra.Db.Exec("DROP TABLE IF EXISTS sessions")
		infra.Db.Exec("DROP TABLE IF EXISTS todos")
		infra.Db.Close()
	}()*/
   
	
	expectedTables := []string{
		enums.CardEntity,
		enums.ReviewEntity,
		enums.QuotesEntity,
		enums.SkinsEntity,
		enums.UserEntity,
		enums.UserCardsEntity,
		enums.SessionEntity,
		"todos",
	}
	 
	var count int
	query := `
	    SELECT COUNT(*) 
		FROM information_schema.tables 
		WHERE table_name IN (?) AND table_schema = 'public'
		`
	err := infra.Db.NewRaw(query,  bun.In(expectedTables)).Scan(ctx, &count)
	assert.NoError(t, err)
	assert.Equal(t,len(expectedTables),count , "Should create all tables")
}


