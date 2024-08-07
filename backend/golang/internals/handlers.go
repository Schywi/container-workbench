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
	"go_fullstack/internals/services"
	"go_fullstack/internals/services/views"
	sComponent "go_fullstack/internals/services/views/components/session"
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
		service := &services.CardServiceImpl{}
		

		component,err := services_views.HandleIndexPage(repos,service,enums.ReviewEntity)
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
		service := &services.CardServiceImpl{}

		response,err := services_views.HandleCarouselTransition(repos,service,enums.ReviewEntity)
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

func (app *Config) getDifficultyPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()
		fmt.Println("getDifficultyHandler:Input")
		background := "bg-[url('https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg')]"
		difficulties := []sComponent.Difficulties{
			{Name: "Easy"   , Background: background },
			{Name: "Medium" , Background: background},
			{Name: "Hard"   , Background: background},
		}
		response := sComponent.Difficulty(difficulties)
		render(ctx, http.StatusAccepted, response)
	}
}


func (app *Config) currentRewardPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()
		fmt.Println("currentReviewPageHandler:Input")

		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		repos := infra.Repositories{
			Card:   cardRepo,
		}
		cardService := &services.CardServiceImpl{}
		sessionService := &services.SessionServiceImpl{}
		service := services.ServicesImpl{
			Card: cardService,
			Session: sessionService,
		}
		view := services_views.InstantiateRewardView(repos,service)
		
		response,err := view.GenerateUserRewardCarousel(ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": enums.UnableToUpdateCarousel,
				"data": err,
			})
		}
		
		
		render(ctx, response.Code, response.Data)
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
		sessionRepo := &infra.SessionRepositoryImpl{}  
		userRepo := &infra.UserRepositoryImpl{}  
		repos := infra.Repositories{
			Card:   cardRepo,
			Review: reviewRepo,
			Session: sessionRepo,
			User: userRepo,
		}
		service := &services.CardServiceImpl{}
		sessionService := services.NewSessionServiceImpl(repos,service)
		
        err := sessionService.ProcessUserSessionData(ctx,session)
	
		if err != nil {
            ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
        }

		ctx.Header("HX-Trigger", "showReward")
        ctx.JSON(http.StatusAccepted, gin.H{"message": enums.ReviewsSavedSuccessfully})
    }
}


