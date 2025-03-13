package db

import (
        "context"
        "testing"

        "github.com/stretchr/testify/assert"
        "github.com/uptrace/bun"

	"go_fullstack/internals/toRefactor/enums"
       // container "go_fullstack/internals/entities/containers" 
)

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

        t.Run("Given: An invalid DSN", func(t *testing.T) {
                dsn := ":invalid_dsn:"
                debug := false

                t.Run("When: NewSQLiteDB is called", func(t *testing.T) {
                        db, err := NewSQLiteDB(dsn, debug)

                        t.Run("Then: It should return an error", func(t *testing.T) {
                                assert.Error(t, err)
                                assert.Nil(t, db)
                        })
                })
        })
}

func TestRegisterModels(t *testing.T) {
        ctx := context.Background()
        dsn := "file::memory:?cache=shared"
        debug := true

        db, err := NewSQLiteDB(dsn, debug)
        assert.NoError(t, err)

        // we should mock a table unrelated because this will give a cycle dependency
        t.Run("Given: A valid bun.DB instance and models", func(t *testing.T) {
                modelsToRegister := []interface{}{
                     //   (*container.ContainerAvailability)(nil),
                      //  (*container.ContainerSessions)(nil),
                      //  (*container.ExcalidrawSessionData)(nil),
                }

                t.Run("When: RegisterModels is called", func(t *testing.T) {
                        err := RegisterModels(ctx, db, modelsToRegister...)

                        t.Run("Then: It should register the models without error", func(t *testing.T) {
                                assert.NoError(t, err)

                                // Verify tables are created
                                var expectedTables = []string{
                                        enums.ContainerAvailability,
                                        enums.ContainerSessions,
                                        enums.ExcalidrawSessionData,
                                }
                                var existingTables []string

                                query := `SELECT name FROM sqlite_master WHERE type='table' AND name IN (?, ?, ?)`
                                err = db.NewRaw(query, bun.In(existingTables)).Scan(ctx, &existingTables)
                                assert.NoError(t, err)
                                assert.ElementsMatch(t, expectedTables, existingTables)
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