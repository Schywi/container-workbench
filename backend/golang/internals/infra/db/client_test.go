package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"
)

type testModel struct {
	bun.BaseModel `bun:"table:test_models"`
	ID            int64 `bun:",pk,autoincrement"`
}

func TestNewSQLiteDB(t *testing.T) {
	t.Run("Given: A valid DSN and debug flag", func(t *testing.T) {
		dsn := "file::memory:?cache=shared"
		debug := true

		t.Run("When: NewSQLiteDB is called", func(t *testing.T) {
			db, err := NewSQLiteDB(dsn, debug)

			t.Run("Then: It should return a valid bun.DB instance and no error", func(t *testing.T) {
				assert.NoError(t, err)
				assert.NotNil(t, db)
			})
		})
	})
}

func TestRegisterModels(t *testing.T) {
	ctx := context.Background()
	dsn := "file::memory:?cache=shared"
	debug := false

	db, err := NewSQLiteDB(dsn, debug)
	assert.NoError(t, err)

	t.Run("Given: A valid bun.DB instance and models", func(t *testing.T) {
		modelsToRegister := []interface{}{
			(*testModel)(nil),
		}

		t.Run("When: RegisterModels is called", func(t *testing.T) {
			err := RegisterModels(ctx, db, modelsToRegister...)

			t.Run("Then: It should register the models without error", func(t *testing.T) {
				assert.NoError(t, err)
			})
		})
	})

	t.Run("Given: An invalid model", func(t *testing.T) {
		invalidModel := "invalid"

		t.Run("When: RegisterModels is called with an invalid model", func(t *testing.T) {
			err := RegisterModels(ctx, db, invalidModel)

			t.Run("Then: it should return an error", func(t *testing.T) {
				assert.Error(t, err)
			})
		})
	})
}
