package infra

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"

	"go_fullstack/internals/models"
	"go_fullstack/internals/enums"
)

func insertCard() error {
	// Card data
	var cardID int64 = 1
	card := []models.Card{
		{
		Name:       "Diana",
		Title:      "The Frost Shurima",
		Categories: []string{"ADC", "Freljord", "Drawing Eyes"},
		CreatedAt:  time.Date(2022, 10, 30, 12, 34, 56, 0, time.UTC),
		},
		{
			Name:       "Ashe",
			Title:      "The Frost Archer",
			Categories: []string{"ADC", "Freljord", "Drawing Eyes"},
			CreatedAt:  time.Date(2022, 10, 30, 12, 34, 56, 0, time.UTC),
		},
	}

	// Insert the card
	cardRes, err := Db.NewInsert().Model(&card).Exec(context.Background())
	log.Info().Err(err).Interface("cardRes", cardRes).Msg("insertCard")

	// Skins data
	skins := []models.Skins{
		{
			Rarity: enums.EpicRarity,
			CardID:     cardID,
			ImageLink:  "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Ashe_8.jpg",
			FlavorText: "Ashe Coven",
		},
		{	
			Rarity: enums.RareRarity,
			CardID:     cardID,
			ImageLink:  "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Ashe_9.jpg",
			FlavorText: "Ashe Championship",
		},
		{	
			Rarity: enums.CommonRarity,
			CardID:     cardID,
			ImageLink:  "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Ashe_7.jpg",
			FlavorText: "Ashe Lunar Festival",
		},
	}

	// Insert the skins
	skinRes, err := Db.NewInsert().Model(&skins).Exec(context.Background())
	log.Info().Err(err).Interface("skinRes", skinRes).Msg("insertCard")

	// Quotes data
	quotes := []models.Quotes{
		{
		
			CardID:   cardID,
			Type:     []string{"exit", "end", "start"},
			Audio:    "https://static.wikia.nocookie.net/leagueoflegends/images/6/60/Ashe_Original_Move_14.ogg/revision/latest",
			Sentence: "Gods and spirits guide us. But our lives... are our own.",
		},
	}

	// Insert the quotes
	quoteRes, err := Db.NewInsert().Model(&quotes).Exec(context.Background())
	log.Info().Err(err).Interface("quoteRes", quoteRes).Msg("insertCard")
	 
	return nil
}


func insertMissionAndReward() error {
	// Create example rewards
	rewards := []models.Reward{
		{
			Type:     enums.SkinsEntity,
			Rarity:   enums.CommonRarity,
			Quantity: 100,
			ImageUrl: "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		},
		{
			Type:     enums.SkinsEntity,
			Rarity:   enums.EpicRarity,
			Quantity: 10,
			ImageUrl: "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
		},
		{
			Type:     enums.SkinsEntity,
			Rarity:   enums.RareRarity,
			Quantity: 1,
			ImageUrl: "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_7.jpg",
		},
	}

	rewardRes, err := Db.NewInsert().Model(&rewards).Exec(context.Background())
	log.Info().Err(err).Interface("rewardRes", rewardRes).Msg("InsertMissionAndReward")
		 

	// Create example missions
	missions := []models.Mission{
		{
			VideoUrl:  "https://www.youtube.com/watch?v=zmUMhMs5vFE",
			Name:      "Mastering Shapes",
			CreatedAt: time.Now(),
			//Rewards:   []*models.Reward{{ID: 1}, {ID: 2}},
		},
		{
			VideoUrl:  "https://www.youtube.com/watch?v=-dqGkHWC5IU&list=PLtG4P3lq8RHHMa7hUnmJipeymnfltckIj",
			Name:      "Mastering Shades",
			CreatedAt: time.Now(),
			//Rewards:   []*models.Reward{{ID: 1}, {ID: 2}},
		},
		{
			VideoUrl:  "https://www.youtube.com/watch?v=-dqGkHWC5IU&list=PLtG4P3lq8RHHMa7hUnmJipeymnfltckIj",
			Name:      "Mastering Shades",
			CreatedAt: time.Now(),
			//Rewards:   []*models.Reward{{ID: 1}, {ID: 2}},
		},
	}
	missionRewards := []models.MissionReward{
		{
			MissionID: 1,
			RewardID: 1,
		},
		{
			MissionID: 2,
			RewardID: 1,
		},
	}
		
	mrRes, err := Db.NewInsert().Model(&missionRewards).Exec(context.Background())
	log.Info().Err(err).Interface("mrRes", mrRes).Msg("InsertMissionAndReward")
	mRes, err := Db.NewInsert().Model(&missions).Exec(context.Background())
	log.Info().Err(err).Interface("mRes", mRes).Msg("InsertMission")
		 
	return nil
}

func fakeGetCards() []string{
	return []string{
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_2.jpg",
		"https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_6.jpg",
	}
}

func insertReview() error {
	review := []models.Review{{
		EloGroup:        int(enums.EloGroupBronze),
		Elo:             string(enums.EloBronze),
		Division:        string(enums.DivisionIII),
		IncorrectAnswers: 0,
		ReviewDates:     []string {time.Now().Format("2006-01-02")},
		ChallengeAttempts: 0,
		CreatedAt:       time.Date(2023, 6, 20, 0, 40, 38, 923000000, time.UTC),
		EntityID:        1,
		EntityType:      string(enums.SkinsEntity),
		UserID:          1,
	},
	{
		EloGroup:        int(enums.EloGroupBronze),
		Elo:             string(enums.EloBronze),
		Division:        string(enums.DivisionIII),
		IncorrectAnswers: 0,
		ReviewDates:     []string {time.Now().Format("2006-01-02")},
		ChallengeAttempts: 0,
		CreatedAt:       time.Date(2023, 6, 20, 0, 40, 38, 923000000, time.UTC),
		EntityID:        2,
		EntityType:      string(enums.MissionEntity),
		UserID:          1,
	},
	{
		EloGroup:        int(enums.EloGroupBronze),
		Elo:             string(enums.EloBronze),
		Division:        string(enums.DivisionIII),
		IncorrectAnswers: 0,
		ReviewDates:     []string {time.Now().Format("2006-01-02")},
		ChallengeAttempts: 0,
		CreatedAt:       time.Date(2023, 6, 20, 0, 40, 38, 923000000, time.UTC),
		EntityID:        2,
		EntityType:      string(enums.SkinsEntity),
		UserID:          1,
	},
	{
		EloGroup:        int(enums.EloGroupBronze),
		Elo:             string(enums.EloBronze),
		Division:        string(enums.DivisionIII),
		IncorrectAnswers: 0,
		ReviewDates:     []string {time.Now().Format("2006-01-02")},
		ChallengeAttempts: 0,
		CreatedAt:       time.Date(2023, 6, 20, 0, 40, 38, 923000000, time.UTC),
		EntityID:        3,
		EntityType:      string(enums.SkinsEntity),
		UserID:          1,
	},

}

	reviewRes, err := Db.NewInsert().Model(&review).Exec(context.Background())
	log.Info().Err(err).Interface("reviewRes", reviewRes).Msg("insertReview")
	 
	return err
}

func insertUserCardsAndMission() error{
	userCards := []models.UserCards{
		{

			UserID:    1,
			SkinID:    1,
			HasReview: true,
		},
		{
	
			UserID:    1,
			SkinID:    2,
			HasReview: false,
		},
	}

	userMission := []models.UserMission{
		{

			UserID:    1,
			MissionID:    1,
			HasReview: false,
		},
		{

			UserID:    1,
			MissionID:    2,
			HasReview: false,
		},
	}
	session := models.Session{
		UserID: 1,
		Difficulty: "Hard",
	}
	sRewads := []models.SessionRewards{{
		SessionID: 1,
		RewardID: 1,
		EntityID: 1,
		EntityType: "skins" ,
        UserID: 1,
		Url: "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
	},
	{
		SessionID: 1,
		RewardID: 2,
		EntityID: 2,
		EntityType: "skins" ,
        UserID: 1,
		Url: "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_7.jpg",
	},
}

	sessionRes, err := Db.NewInsert().Model(&session).Exec(context.Background())
	sRewardsRes, err := Db.NewInsert().Model(&sRewads).Exec(context.Background())
	log.Info().Err(err).Interface("sessionRes", sessionRes).Msg("insertUserCardsAndMission")
	log.Info().Err(err).Interface("sRewardsRes", sRewardsRes).Msg("insertUserCardsAndMission")
	 
	
	usercardsRes, err := Db.NewInsert().Model(&userCards).Exec(context.Background())
	log.Info().Err(err).Interface("usercardsRes", usercardsRes).Msg("insertUserCardsAndMission")
	 
	userMissionRes, err := Db.NewInsert().Model(&userMission).Exec(context.Background())
	log.Info().Err(err).Interface("userMissionRes", userMissionRes).Msg("insertUserCardsAndMission")
	return err
}



