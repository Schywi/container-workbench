package internals

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"

	//"github.com/rs/zerolog/log"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/services"
	"go_fullstack/internals/services/views"
	"go_fullstack/views"
	sComponent "go_fullstack/views/components/session"
)

const appTimeout = time.Second * 10

func render(ctx *gin.Context, status int, template templ.Component) error {
	ctx.Status(status)
	template.Render(ctx.Request.Context(), os.Stdout)
	return template.Render(ctx.Request.Context(), ctx.Writer)
}


func (app *Config) livenessHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//ctx.JSON(http.StatusOK, gin.H{
		//	"data": "Alive",
		//})
  
		session := &services.SessionServiceImpl{}
		sessionRepo := &infra.SessionRepositoryImpl{} 
		session.
        

		render(ctx, http.StatusOK, views.IndexCanvas())
	}
}


// views
func (app *Config) indexPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()

		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		sessionRepo := &infra.SessionRepositoryImpl{}
		userRepo := &infra.UserRepositoryImpl{}
		repos := infra.Repositories{
			Card:    cardRepo,
			Review:  reviewRepo,
			Session: sessionRepo,
			User:    userRepo,
		}
		var userId int64 = 1
		service := services.NewCardServiceImpl(repos,userId)
       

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

func (app *Config) getMissionPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()

		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		sessionRepo := &infra.SessionRepositoryImpl{}
		userRepo := &infra.UserRepositoryImpl{}
		missionRepo :=  &infra.MissionRepositoryImpl{}
		repos := infra.Repositories{
			Card:    cardRepo,
			Review:  reviewRepo,
			Session: sessionRepo,
			User:    userRepo,
			Mission: missionRepo, 
		}

		var userId int64 = 1
		

		services := services.NewMissionServiceImpl(repos, userId)
		mission , err := services.GetMissionsForToday(ctx)
	//	fmt.Println("GetMissionsForToday:mission", mission)
		if err != nil  || mission == nil{
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": enums.UnableToFetchTodayCardReviews,
				"data": err,
			})
			return 
		}
		component := sComponent.Mission(mission)
		//fmt.Println("GetMissionsForToday:component", component)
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
		sessionRepo := &infra.SessionRepositoryImpl{}
		userRepo := &infra.UserRepositoryImpl{}
		repos := infra.Repositories{
			Card:    cardRepo,
			Review:  reviewRepo,
			Session: sessionRepo,
			User:    userRepo,
		}
		
		response,err := services_views.HandleCarouselTransition(repos,enums.ReviewEntity)
		if err != nil  || response == nil{
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": enums.UnableToUpdateCarousel,
				"data": err,
			})
			return
		}

		if response.Code == 286 {
			ctx.Header("HX-Trigger", "endSession")
			
		}
	//	log.Info().Interface("template",response).Msg("currentReviewPageHandler")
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
			{Name: "easy"   , Background: background },
			{Name: "medium" , Background: background},
			{Name: "hard"   , Background: background},
		}
		response := sComponent.Difficulty(difficulties)
		render(ctx, http.StatusAccepted, response)
	}
}


func (app *Config) currentRewardPageHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, cancel := context.WithTimeout(context.Background(), appTimeout)
		defer cancel()
		fmt.Println("currentRewardPageHandler:Input")

		reviewRepo := &infra.ReviewRepositoryImpl{} // Instantiate the actual implementation
		cardRepo := &infra.CardRepositoryImpl{}     // Instantiate the actual implementation
		sessionRepo := &infra.SessionRepositoryImpl{}
		userRepo := &infra.UserRepositoryImpl{}
		repos := infra.Repositories{
			Card:    cardRepo,
			Review:  reviewRepo,
			Session: sessionRepo,
			User:    userRepo,
		}
		cardService := &services.CardServiceImpl{}
		sessionService := &services.SessionServiceImpl{}
		service := services.ServicesImpl{
			Card: cardService,
			Session: sessionService,
		}
		var userID int64 = 1
		view := services_views.InstantiateRewardView(repos,service,userID)
		
		response,err := view.GenerateUserRewardCarousel(ctx)
	//	log.Info().Interface("response", response).Msg("GenerateUserRewardCarousel-handler")
		if err != nil || response == nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": enums.UnableToUpdateCarousel,
				"data": err,
			})
			return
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
		var userId int64 = 1
		service := services.NewCardServiceImpl(repos,userId)
		sessionService := services.NewSessionServiceImpl(repos,service,session.UserID)
		
        err := sessionService.ProcessUserSessionData(ctx,session)
	
		if err != nil {
            ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
        }

		// send the Reward component instead of an event 
		ctx.Header("HX-Trigger", "showReward")
        ctx.JSON(http.StatusAccepted, gin.H{"message": enums.ReviewsSavedSuccessfully})
    }
}


