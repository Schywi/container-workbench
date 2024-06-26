package infra

import (
	"log"
	"math/rand/v2"
    "go_fullstack/internals/models"
    "context"
	"fmt"
)
func InsertTodo(description string) (*models.Todo, error) {
	log.Print("InsertTodo-input", description)
	// sqlite do not have autoincrement support
    todo := &models.Todo{Description: description, Id: rand.Int64()}
    res, err := Db.NewInsert().Model(todo).Exec(context.Background())
	log.Print("InsertTodo-dbRes", res)
    if err != nil {
        return nil, fmt.Errorf("failed to insert todo: %w", err)
    }
	log.Print("InsertTodo-output", todo)
    return todo, nil
}

func GetTodo() ([]models.Todo, error) {
	todos := make([]models.Todo, 0)
    log.Print("GetTodo-input ", todos)
	res := Db.NewSelect().Model(&todos).Scan(context.Background(), &todos)
	// .Exec()
	log.Print("GetTodoo-dbRes ", res)
	log.Print("GetTodo-output ", todos)
    return todos, nil
}


