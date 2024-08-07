package infra

import (
	"context"
	"fmt"
	"time"

	"go_fullstack/internals/models"
	"go_fullstack/internals/enums"
)

func insertCard() error {
	// Card data
	var cardID int64 = 1
	card := models.Card{
		Name:       "Ashe",
		Title:      "The Frost Archer",
		Categories: []string{"ADC", "Freljord", "Drawing Eyes"},
		CreatedAt:  time.Date(2022, 10, 30, 12, 34, 56, 0, time.UTC),
	}

	// Insert the card
	cardRes, err := Db.NewInsert().Model(&card).Exec(context.Background())
	if err != nil {
		fmt.Println("insertCard:card-output", err)
		return fmt.Errorf("error inserting card: %w", err)
	}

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
	}

	// Insert the skins
	skinRes, err := Db.NewInsert().Model(&skins).Exec(context.Background())
		if err != nil {
			fmt.Println("insertCard:skinLoop-output", err)
			return fmt.Errorf("error inserting skin: %w", err)
		}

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
	if err != nil {
		fmt.Println("insertCard:quoteLoop-output", err)
		return fmt.Errorf("error inserting quote: %w", err)
	}
	
	fmt.Println("insertCard-output:res", cardRes,skinRes , quoteRes )
	return nil
}


func InsertMissionAndReward() error {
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
			ImageUrl: "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Kayle_67.jpg",
		},
	}

	_, err := Db.NewInsert().Model(&rewards).Exec(context.Background())
		if err != nil {
			return err
		}

	// Create example missions
	missions := []models.Mission{
		{
			VideoUrl:  "https://www.youtube.com/watch?v=zmUMhMs5vFE",
			Name:      "Mastering Shapes",
			CreatedAt: time.Now(),
			Rewards:   []int64{rewards[0].ID, rewards[1].ID},
		},
		{
			VideoUrl:  "https://www.youtube.com/watch?v=-dqGkHWC5IU&list=PLtG4P3lq8RHHMa7hUnmJipeymnfltckIj",
			Name:      "Mastering Shades",
			CreatedAt: time.Now(),
			Rewards:   []int64{rewards[1].ID},
		},
	}

	_, err = Db.NewInsert().Model(&missions).Exec(context.Background())
	if err != nil {
		return err
	}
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
		EntityID:        1,
		EntityType:      string(enums.MissionEntity),
		UserID:          1,
	},

}

	res, err := Db.NewInsert().Model(&review).Exec(context.Background())
	if err != nil {
		fmt.Println("inserReview-output:err", err)
	}
	fmt.Println("inserReview-output:res", res)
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
		//Entities: []*models.SessionEntities{{IDs: []int64{1}, Type: "skins"}},
		//Rewards: []*models.SessionRewards{{RewardID: 1,EntityID: 1, EntityType:"skins" }},
	}
	_, err := Db.NewInsert().Model(&session).Exec(context.Background())
	if err != nil {
		fmt.Println("inserSession-output:err", err)
	}
	cards, err := Db.NewInsert().Model(&userCards).Exec(context.Background())
	missions, err := Db.NewInsert().Model(&userMission).Exec(context.Background())
	if err != nil {
		fmt.Println("inserReview-output:err", err)
	}
	fmt.Println("inserReview-output:cards", cards)
	fmt.Println("inserReview-output:missions", missions)
	return err
}



