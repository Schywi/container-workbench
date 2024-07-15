package internals

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/models"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/services"
	"go_fullstack/views"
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
		/*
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
		fmt.Println("Fetched todos:", viewsTodos)*/
		var viewsTodos []*views.Todo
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
		fmt.Println("userIDParam:", userIDParam)
		userID, err := strconv.ParseInt(userIDParam, 10, 64)

		fmt.Println("userID:", userID)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"message": enums.UnableToParse})
			return
		}

		if err := dto.Validate.Var(userID, "required"); err != nil {
            ctx.JSON(http.StatusBadRequest, gin.H{"message": enums.InvalidCardData})
            return
        }
		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
		}

		fmt.Println("getCardsHandler-userID:", userID)
		status := services.GetCardsForTodayReviewService(userID, repos)
		ctx.JSON(status.Code, gin.H{
			"message": status.Message,
			"data": status.Data,
		})
	}
}

func (app *Config) createSessionHandler() gin.HandlerFunc {
    return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()

        var session dto.Session
        if err := ctx.ShouldBindJSON(&session); err != nil {
            ctx.JSON(http.StatusBadRequest, gin.H{"message": enums.UnableToUnmarshal})
            return
        }

		fmt.Printf("FetchUserReviewBySkins-output: %+v\n", session)
        if err := dto.Validate.Struct(session); err != nil {
            ctx.JSON(http.StatusBadRequest, gin.H{"message": enums.InvalidSessionData})
            return
        }

		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
		}
        status := services.ProcessUserSessionData(session,repos)
        ctx.JSON(status.Code, gin.H{"message": status.Message})
    }
}


