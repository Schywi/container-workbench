package services

import (
	"time"
	"fmt"
	"database/sql"
	"context"
	"sync"

	"github.com/rs/zerolog/log"

	"go_fullstack/internals/dto"
	"go_fullstack/internals/enums"
	"go_fullstack/internals/infra"
	"go_fullstack/internals/models"
)

type SessionService interface {
	GetCarouselItems(ctx context.Context, userID int64, repos infra.Repositories) (*models.SkinIDs, error)
}


type SessionServiceImpl struct {
	wg          sync.WaitGroup
	mu          sync.RWMutex
	errors      []error

	repos       infra.Repositories
	userID      int64
	cardService CardService
}

type ServicesImpl struct {
	Card    CardService
	Session SessionService

}

type fromCache func() (*models.SkinIDs, error) 
type updateFunctions func(context.Context, infra.UpdateReviewsInput) (sql.Result, error)
type cacheParams struct {
	key        string
	setFunc    func() (*models.SkinIDs, error)
	updateRepo updateFunctions
	eType      string
	cached     *models.SkinIDs
}


const (
	sType =  enums.SkinsEntity
	mType = enums.MissionEntity
)

func NewSessionServiceImpl(repos infra.Repositories, cardService CardService, userID int64) *SessionServiceImpl {
	return &SessionServiceImpl{
		repos:       repos,
		cardService: cardService,
		errors:      make([]error, 0),
		userID:      userID,
	}
}

func (s *SessionServiceImpl) GetCarouselItems(ctx context.Context, userID int64, repos infra.Repositories) (*models.SkinIDs, error) {
	log.Info().Msg("GetCarouselItems-session")
	toCache := models.Initialize()
	session,err := repos.Session.GetTodaySessionRewards(ctx,userID)
	log.Info().Interface("session",session).Msg("GetCarouselItems")
	if err != nil {
		return nil, err
	}
	toCache.Images = extractImageLinks(session)
	
	return toCache, nil
}

 // can be more generic
func extractImageLinks(skins []models.SessionRewards) []string {
	images := make([]string, 0, len(skins))
	for _, skin := range skins {
		images = append(images, skin.Url)
	}
	return images
}


func (s *SessionServiceImpl) StartSession() {
	
}

// ProcessUserSessionData processes the user session data by updating reviews and distributing rewards.
//
// It checks if there are any new cards reviewed, inserts new reviews if necessary, updates the review dates,
// It checks if there are any new missions reviewed , inserts new reviews if necessary, updates the review dates,
// It updates the UserCards and UserMission HasReview property to true
// generates rewards based on the mission reward, and inserts the session data into the database.
func (s *SessionServiceImpl) ProcessUserSessionData(ctx context.Context, session dto.Session) error {
	log.Info().Msg("ProcessUserSessionData-input")
	ctx, cancel := context.WithCancel(ctx)
    defer cancel()
    params := s.initializeParams(ctx,session.UserID)
	erros := s.updateCacheParams(ctx,params)
	if len(erros) > 0 {
		for _,e := range erros {
			return e
		}
	}
	nextDate, _ := NextDateReviewAlgorithm()
    
	erros = s.processEntityAsync(ctx,nextDate,params)
	if len(erros) > 0 {
		for _,e := range erros {
			return e
		}
	}
	
	err := s.distributeRewardsAndSaveSession(ctx, session)
	if err != nil {
		log.Info().Err(err).Msg("InsertSession-Error")
		return err
	}
	return nil
}

func (s* SessionServiceImpl) distributeRewardsAndSaveSession(ctx context.Context ,session dto.Session) error {
	log.Info().Msg("distributeRewardsAndSaveSession")
	toInsert := models.InstantiateSessionStruct(session)
	sessionID, err := s.repos.Session.InsertSession(ctx, toInsert)
	 
	if err != nil {
		return err
	}
	rewards, err := GenerateRewards(ctx, s.repos,s.userID , sessionID)
	if err != nil {
		return err
	}
	
	err = s.repos.Session.InsertSessionRewards(ctx,rewards)
	if err != nil {
		return err
	}
   return nil
}
// Need to add a context timeout 
func (s *SessionServiceImpl) updateCacheParams(ctx context.Context,params []cacheParams) []error {
	log.Info().Interface("params", params).Msg("updateCacheParams-input")
	timeoutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for i := range params {
		p := &params[i] 
		log.Info().Interface("updateCacheParams-p", p)
        s.wg.Add(1)
		go s.fetchCacheAsync(timeoutCtx, p)
		if len(s.errors) > 0 {
			return s.errors
		}
    }

	log.Info().Interface("params", params).Msg("updateCacheParams-debug")
	s.wg.Wait()
	if len(s.errors) > 0 {
		return s.errors
	}
return nil
}



 // Process each param and create or update resources
func (s *SessionServiceImpl) processEntityAsync(ctx context.Context, nextDate string, params []cacheParams) ([]error) {
	log.Info().Msg("processEntityAsync")
	
	defer ctx.Done()
	for i := range params {
		p := &params[i] 
		if p.cached == nil {
			err := fmt.Errorf("Not able to set cache")
			return []error{err}
		}
		fmt.Printf("processEntityAsync-type: %+v\n", p.eType)
		

		log.Info().Str("Type",p.eType).Msg("processEntityAsync")

		s.wg.Add(1)
		go s.insertReviewsIfNeeded(ctx, p.eType, p.cached.New)
		s.wg.Wait()
	    s.wg.Add(2)
		go s.updateReviews(ctx,nextDate, sType, p.cached.IDs)
		go s.updateUserEntities(ctx,sType ,p.cached.IDs, p.updateRepo)
    }
	s.wg.Wait()
	
	if len(s.errors) > 0 {
       return  s.errors
    }
	return nil
}

func (s *SessionServiceImpl) initializeParams(ctx context.Context, userID int64) []cacheParams {
    log.Info().Msg("initializeParams")
	if s.repos.Card == nil || s.repos.User == nil {
        log.Error().Msg("repos is nil")
    }
	
	params :=  []cacheParams{
        {
            key: rKey,
            setFunc: func() (*models.SkinIDs, error) {
				log.Info().Msg("setFunc-input")
               // return s.cardService.GetCardsForTodayReviewService(ctx, userID, s.repos)
			   return &models.SkinIDs{},fmt.Errorf("failed to fetch rKey cache")
            },// 
            updateRepo: func(ctx context.Context , params infra.UpdateReviewsInput) (sql.Result, error) {
				log.Info().Msg("updateRepo-reviews")
			   return s.repos.User.UpdateUserCards(ctx, params)
            },
            eType:      sType,
        },
        {
            key: mKey,
            setFunc: func() (*models.SkinIDs, error) {
				log.Info().Msg("setFunc-input")
                return &models.SkinIDs{}, fmt.Errorf("failed to fetch mKey cache")
            },
            updateRepo: func(ctx context.Context , params infra.UpdateReviewsInput) (sql.Result, error) {
				log.Info().Msg("updateRepo-missions")
			   return s.repos.User.UpdateUserMissions(ctx,params)
            },
            eType:      mType,
        },
    }
	return params
}

// what happens if it return an error?
func (s *SessionServiceImpl) fetchCacheAsync(ctx context.Context, p *cacheParams) {
	log.Info().Msg("fetchCacheAsync")
	defer s.wg.Done()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	select {
		case <-ctx.Done():
		 fmt.Println("Hey! Shantanu. Thanks for stopping my goroutine :)")
		 return
		default:
		 fmt.Println("My Goroutine is running :(")
		 s.mu.Lock()
		 defer s.mu.Unlock()
		 cache, err := s.getCacheOrFetch(ctx, p.key, p.setFunc)
	 	 if err != nil {
			s.SetError(ctx, err)
			cancel()
			return 
		}
		p.cached = cache
	}

	return 
}

func (s *SessionServiceImpl) SetError(ctx context.Context, erros error) {
	log.Info().Err(erros).Msg("SetError")
	s.mu.Lock()
	s.errors = append(s.errors, erros)
	defer s.mu.Unlock()
	defer ctx.Done()
}


func (s *SessionServiceImpl) getCacheOrFetch(ctx context.Context, key string, fetchFunc fromCache) (*models.SkinIDs, error) {
	log.Info().Msg("getCacheOrFetch")
	cached, err := infra.GetCache[*models.SkinIDs](ctx, key)
	if err != nil {
		return fetchFunc()
	}
	
	return cached, nil
}

func (s *SessionServiceImpl) insertReviewsIfNeeded(ctx context.Context, entityType string, newEntities []int64) (sql.Result) {
	log.Info().Interface("newEntities",newEntities).Str("entityType",entityType).Msg("insertReviewsIfNeeded")
	defer s.wg.Done() 
	if len(newEntities) > 0 {
		reviews := models.CreateReviewsFromEntityIfNotExist(s.userID, entityType, newEntities)
		toReview := models.Reviews{Reviews: reviews}
		log.Info().Interface("toReview",toReview)
		res, err := s.repos.Review.InsertReviews(ctx,toReview)
		if err != nil || res == nil{
			s.SetError(ctx, fmt.Errorf(enums.UnableToInsertReviews + entityType + "<- %w", err))
		}

		log.Info().Interface("insertReviewsIfNeeded-output",res)
		return res
	}
	return nil
	//defer ctx.Done()
}

// TODO: Should not update or add the nextDate if there is already a registry of today in the array
func (s *SessionServiceImpl) updateReviews(ctx context.Context,nextDate string, entityType string, entityIDs []int64) (sql.Result){
	log.Info().Str("entityType",entityType).Msg("updateReviews")
	defer s.wg.Done()
	params := infra.UpdateReviewsInput{
		UserID:     s.userID,
		NextDate:   nextDate,
		EntityType: entityType,
		EntityIDs:  entityIDs,
	}
	res, err := s.repos.Review.UpdateReviewsWithNextDate(ctx,params)
	if err != nil || res == nil{
		s.SetError(ctx, fmt.Errorf(enums.UnableToUpdateEntities + params.EntityType + "<- %w", err))
	}
	log.Info().Interface("response",res).Msg("updateReviews-output")
	return res
	//defer ctx.Done()
}

// to Refactor
func (s *SessionServiceImpl) updateUserEntities(ctx context.Context,entityType string,newEntities []int64, updateFunc updateFunctions) (sql.Result) {
	log.Info().Str("entityType",entityType).Msg("updateUserEntities")
	defer s.wg.Done()
	params := infra.UpdateReviewsInput{
		UserID:    s.userID,
		EntityType: entityType,
		EntityIDs: newEntities,
	}
	log.Info().Interface("params",params).Msg("updateUserEntities-debug")
	fmt.Printf("updateUserEntities-TEST: %+v\n", params)
	res,err := updateFunc(ctx,params) 
	if err != nil || res == nil  {
		s.SetError(ctx, fmt.Errorf(enums.UnableToUpdateEntities + params.EntityType + " %w", err))
	}
	
	return res
	//defer ctx.Done()
}






