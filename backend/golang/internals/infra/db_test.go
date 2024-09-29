package infra

import (
	"context"
	"testing"

	
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"

	"go_fullstack/internals/enums"
)


func TestInitDB(t *testing.T) {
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


