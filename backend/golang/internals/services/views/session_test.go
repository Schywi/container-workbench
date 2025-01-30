package services_views

import (
	"context"
	"fmt"
	"io"
	//"net/http"
	"os"

	"strconv"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"go_fullstack/internals/infra"
	//"go_fullstack/internals/models"
	
	"go_fullstack/internals/enums"
	"go_fullstack/internals/services"
)



// WORKS
func TestInitializeCarousel(t *testing.T) {
	t.Skip()
	var userID int64 = 1
	ctx, repos, services, key := setupTestEnvironment()
    
	tests := []struct {
			name            string
			service         CarouselService
			key             string
			expectedTestID  string
			setupFunc       func(t *testing.T)
		}{
			{
				name:           "should initialize and populate CarouselResult struct if carousel array is not cached (sessionService)",
				service:        services.Session,
				key:            enums.RewardEntity,
				expectedTestID: "currentReviewTemplate",
				setupFunc:      func(t *testing.T) {},
			},
			{
				name:           "should initialize and populate CarouselResult struct if carousel array is not cached (cardService)",
				service:        services.Card,
				key:            enums.ReviewEntity,
				expectedTestID: "currentReviewTemplate",
				setupFunc:      func(t *testing.T) {},
			},
			{
				name:           "should return listLength if carousel is cached",
				service:        services.Card,
				key:            enums.ReviewEntity,
				expectedTestID: "",
				setupFunc: func(t *testing.T) {
					infra.ClearCache(ctx, []string{listKey + key})
					images := []string{
						"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
						"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
						"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
					}
					for _, image := range images {
						err := infra.Redis.RPush(ctx, listKey+key, image).Err()
						if err != nil {
							t.Error("expected images to be saved, but it wasn't %w", err)
						}
					}
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tt.setupFunc(t)
				
				if tt.expectedTestID != "" {
					result , err := initializeCarousel(ctx, userID, repos, tt.service, key)
				    assert.Nil(t, err)
					assert.NotNil(t, result.Component)
					testTemplateRendering(t, ctx, result.Component, tt.expectedTestID)
				} else {
					length,err := getCarouselLenght(ctx, key)
				    assert.Nil(t, err)
					assert.Greater(t, length,0)
					assert.Equal(t, 3, int(length))
				}
			})
		}
	
}

// works
func TestGetCurrentImageIndex(t *testing.T){
	t.Skip()
	ctx, _, _, key := setupTestEnvironment()
	tests := []struct {
		name           string
		expectedIndex  int64
		setupFunc      func()
	}{
		{
			name:          "should return default index if not present",
			expectedIndex: 0,
			setupFunc:     func() { infra.ClearCache(ctx, []string{varKey + key}) },
		},
		{
			name:          "should return current index if present",
			expectedIndex: 2,
			setupFunc: func() {
				currentIndex := strconv.Itoa(2)
				infra.Redis.Set(ctx, varKey+key, currentIndex, 0).Result()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupFunc()
			index, err := getCurrentImageIndex(ctx, key)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedIndex, index)
		})
	}
}
 
// works
func TestHandleLastImage(t *testing.T){
	t.Skip()
	ctx, _, _,_ := setupTestEnvironment()
	t.Run("should handle last image", func(t *testing.T) {
		key := "Test"
		url := "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg"
		status, err := handleLastImage(ctx, url, key, 1)

		assert.NoError(t, err)
		assert.Equal(t, enums.HTTPStatusStopHtmxPolling, status.Code)
		assert.NotNil(t, status.Data)
		assert.Contains(t, status.Message, enums.CardsFetchedSuccessfully)
	})
}
 

// work
func TestHandleIndexPage(t *testing.T) {
	t.Skip()
	ctx, repos, services, key := setupTestEnvironment()
	//key := enums.ReviewEntity
	tests := []struct {
		name            string
		expectedTestID  string
	}{
		{
			name:           "should initialize and return index page component based on cardService",
			expectedTestID: "indexTemplate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			infra.ClearCache(ctx, []string{listKey + key})
			component, err := HandleIndexPage(repos, services.Card, key)
			assert.NoError(t, err)
			assert.NotNil(t, component)
			testTemplateRendering(t, ctx, component, tt.expectedTestID)
		})
	}
}

// TO run without mocked cache need to execute TestHandleIndexPage to populate te cache
func TestHandleCarouselTransition(t *testing.T) {
	t.Skip()
	ctx, repos, _, key := setupTestEnvironment()
	images := []string{
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
	}

	for _, image := range images {
		infra.Redis.RPush(ctx, listKey+key, image).Err()
	}

	tests := []struct {
		name            string
		expectedCode    int
		expectedMessage string
		expectedTestID  string
		setupFunc       func()
	}{
		/*{
			name:            "should handle carousel transition with provided cache",
			expectedCode:    http.StatusOK,
			expectedMessage: enums.CardsFetchedSuccessfully,
			expectedTestID:  "currentReviewTemplate",
			setupFunc:       func() {},
		},
		{
			name:            "should handle last image transition with provided cache",
			expectedCode:    enums.HTTPStatusStopHtmxPolling,
			expectedMessage: enums.CardsFetchedSuccessfully,
			expectedTestID:  "currentReviewTemplate",
			setupFunc: func() {
				infra.Redis.Set(ctx, varKey+key, strconv.Itoa(1), 0).Result()
			},
		},*/
		{
			name:            "should not handle the carousel if there is no cached data",
			expectedCode:     0,
			expectedMessage: "",
			expectedTestID:  "",
			setupFunc: func() {
				infra.ClearCache(ctx, []string{listKey + key})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupFunc()
			res, err := HandleCarouselTransition(repos, key)
			if tt.expectedMessage == "" {
				assert.NotNil(t,err)
				assert.Error(t,err)
				assert.Nil(t,res)
				return 
			}
			assert.NoError(t, err)
			assert.Nil(t,err)
		    assert.NotNil(t,res)
			assert.Equal(t, tt.expectedCode, res.Code)
			assert.Contains(t, res.Message, tt.expectedMessage)
			assert.NotNil(t, res.Data)
			if res.Data == nil {
				t.Errorf(enums.UnableToUpdateCarousel)
			}
			testTemplateRendering(t, ctx, res.Data, tt.expectedTestID)
		})
	}
}


func setupTestEnvironment() (context.Context, infra.Repositories, services.ServicesImpl, string) {
	ctx := context.Background()
	var userId int64 = 1

	reviewRepo := &infra.ReviewRepositoryImpl{}
	cardRepo := &infra.CardRepositoryImpl{}
	sessionRepo := &infra.SessionRepositoryImpl{}
	userRepo := &infra.UserRepositoryImpl{}

	repos := infra.Repositories{
		Card:    cardRepo,
		Review:  reviewRepo,
		Session: sessionRepo,
		User:    userRepo,
	}

	key := "test"
	cardService :=  services.NewCardServiceImpl(repos, userId)
	services := services.ServicesImpl{
		Card: cardService,
		Session: services.NewSessionServiceImpl(repos, cardService, userId),		
	}

	return ctx, repos, services, key
}

func testTemplateRendering(t *testing.T, ctx context.Context, component templ.Component, expectedTestID string) {
	r, w := io.Pipe()
	go func() {
		_ = component.Render(ctx, w)
		_ = component.Render(ctx, os.Stdout)// - debug only
		_ = w.Close()
	}()
	doc, err := goquery.NewDocumentFromReader(r)
	assert.NoError(t, err)
	element := doc.Find(fmt.Sprintf(`[data-testid="%s"]`, expectedTestID))
	assert.NotNil(t, element)
	if element.Length() == 0 {
		t.Errorf("expected data-testid attribute to be rendered, but it wasn't")
	}
	
}