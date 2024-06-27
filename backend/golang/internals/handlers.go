package internals

import (
	"context"
	"fmt"
	"go_fullstack/internals/models"
	"go_fullstack/internals/services"
	"go_fullstack/views"
	"net/http"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const appTimeout = time.Second * 10

func render(ctx *gin.Context, status int, template templ.Component) error {
	ctx.Status(status)
	return template.Render(ctx.Request.Context(), ctx.Writer)
}

func (app *Config) indexPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()

		todos, err := app.getAllTodosService()
		if err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}

		var viewsTodos []*views.Todo
		for _, todo := range todos {
			viewsTodo := &views.Todo{
				Id:          strconv.FormatInt(todo.Id, 10),
				Description: todo.Description,
			}
			viewsTodos = append(viewsTodos, viewsTodo)
		}
		fmt.Println("Fetched todos:", viewsTodos)
		render(ctx, http.StatusOK, views.Index(viewsTodos))
	}
}

func (app *Config) createTodoHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		description := ctx.PostForm("description")
		defer cancel()

		newTodo := models.TodoRequest{
			Description: description,
		}
		fmt.Println("To create todos:", newTodo)
		data, err := app.createTodoService(&newTodo)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}
		fmt.Println("Created todos:", data)
		ctx.JSON(http.StatusCreated, data)
	}
}

func (app *Config) getCardsHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()
		userIDParam := ctx.Query("userId")
		userID , err := uuid.Parse(userIDParam)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid userId parameter"})
			return
		}
		 
		fmt.Println("getCardsHandler-userID:", userID)
		data, err := services.GetCardsForTodayReviewService(userID)
		if err != nil {
			// TODO - create correct error message
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}
		fmt.Println("Get cards:", data)
		ctx.JSON(http.StatusCreated, data)
	}
}

func (app *Config) deleteTodoHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		id := ctx.Param("id")
		defer cancel()

		data, err := app.deleteTodoService(id)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}

		ctx.JSON(http.StatusAccepted, fmt.Sprintf("Todo with ID: %s deleted successfully!!", data))
	}
}