package internals

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
	"go_fullstack/internals/services"
	"go_fullstack/internals/services/views"
	"go_fullstack/views/components"
)

const appTimeout = time.Second * 10

func render(ctx *gin.Context, status int, template templ.Component) error {
	ctx.Status(status)
	return template.Render(ctx.Request.Context(), ctx.Writer)
}

// views
func (app *Config) indexPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()

		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
		}

		component,err := services_views.HandleIndexPage(repos)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": enums.UnableToFetchTodayCardReviews,
				"data": err,
			})
		}
		
		render(ctx, http.StatusOK, component)
	}
}
func (app *Config) currentReviewPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()
		fmt.Println("currentReviewPageHandler:Input")

		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
		}

		response,err := services_views.HandleCarouselTransition(repos)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": enums.UnableToUpdateCarousel,
				"data": err,
			})
		}
		if response.Code == 286 {
			ctx.Header("HX-Trigger", "endSession")
		}
		
		render(ctx, response.Code, response.Data)
	}
}

func (app *Config) getDifficultyHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()
		fmt.Println("getDifficultyHandler:Input")
		background := "bg-[url('https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg')]"
		difficulties := []components.Difficulties{
			{Name: "Easy"   , Background: background },
			{Name: "Medium" , Background: background},
			{Name: "Hard"   , Background: background},
		}
		response := components.Difficulty(difficulties)
		render(ctx, http.StatusAccepted, response)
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


func (app *Config) createSessionHandler() gin.HandlerFunc {
    return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()

		difficulty := ctx.Query("difficulty")
		fmt.Println("difficulty:", difficulty)

	 
        session := dto.Session{Difficulty: difficulty, UserID: 1}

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
        err := services.ProcessUserSessionData(ctx,session,repos)
	
		if err != nil {
            ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
        }

        ctx.JSON(http.StatusAccepted, gin.H{"message": enums.ReviewsSavedSuccessfully})
    }
}


