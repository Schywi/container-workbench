package infra

import (
	"context"
	"testing"
	"strings"

	
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"

	"go_fullstack/internals/enums"
)


func TestInitDB2(t *testing.T) {
	//log.Printf("TestInitDB-input")
	t.Skip()
	ctx := context.Background()
	
	expectedTables := []string{
		enums.CardEntity,
		enums.ReviewEntity,
		enums.QuotesEntity,
		enums.SkinsEntity,
		enums.UserEntity,
		enums.UserCardsEntity,
		enums.SessionEntity,
	}
	 
	var count int
	query := `
	    SELECT COUNT(*) 
		FROM information_schema.tables 
		WHERE table_name IN (?) AND table_schema = 'public'
		`
	err := Db.NewRaw(query,  bun.In(expectedTables)).Scan(ctx, &count)
	assert.NoError(t, err)
	assert.Equal(t,len(expectedTables),count , "Should create all tables")
}

func TestInitDB(t *testing.T) {
	// Initialize the database (if not already initialized)
	InitDB()

	ctx := context.Background()

	// List of expected table names
	expectedTables := []string{
		enums.CardEntity,
		enums.ReviewEntity,
		enums.QuotesEntity,
		enums.SkinsEntity,
		enums.UserEntity,
		enums.UserCardsEntity,
		enums.SessionEntity,
	}

	// Query sqlite_master to check for table existence
	var existingTables []string
	query := `
	    SELECT name 
	    FROM sqlite_master 
	    WHERE type='table' AND name IN (?` + strings.Repeat(", ?", len(expectedTables)-1) + `)
	`
	err := Db.NewRaw(query, bun.In(expectedTables)).Scan(ctx, &existingTables)
	assert.NoError(t, err)
	assert.ElementsMatch(t, expectedTables, existingTables, "All expected tables should exist")
}



