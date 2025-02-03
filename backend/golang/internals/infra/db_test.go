package infra

import (
	"context"
	"fmt"
	 
	"testing"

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
	// Works in PG
	query := `
	    SELECT COUNT(*) 
		FROM information_schema.tables 
		WHERE table_name IN (?) AND table_schema = 'public'
		`
	err := Db.NewRaw(query, bun.In(expectedTables)).Scan(ctx, &count)
	assert.NoError(t, err)
	assert.Equal(t, len(expectedTables), count, "Should create all tables")
}

 

// Works
func TestInitDB(t *testing.T) {
	t.Skip()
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
		enums.ContainerAvailability,
		enums.ContainerSessions,
	}

	// Query sqlite_master to check for table existence using a single placeholder for bun.In.
	var existingTables []string
	query := `
        SELECT name 
        FROM sqlite_master 
        WHERE type='table' AND name IN (?)
    `
	err := Db.NewRaw(query, bun.In(expectedTables)).Scan(ctx, &existingTables)
	assert.NoError(t, err)
	fmt.Print("Existing tables", existingTables)
	assert.ElementsMatch(t, expectedTables, existingTables, "All expected tables should exist")
}
