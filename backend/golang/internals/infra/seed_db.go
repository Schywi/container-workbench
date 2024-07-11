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

			CardID:     cardID,
			ImageLink:  "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Ashe_8.jpg",
			FlavorText: "Ashe Coven",
		},
		{	
		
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

func insertReview() error {
	review := models.Review{
		EloGroup:        int(enums.EloGroupBronze),
		Elo:             string(enums.EloBronze),
		Division:        string(enums.DivisionIII),
		IncorrectAnswers: 0,
		ReviewDates:     []string {time.Now().Format("2006-01-02")},
		ChallengeAttempts: 0,
		CreatedAt:       time.Date(2023, 6, 20, 0, 40, 38, 923000000, time.UTC),
		EntityID:        1,
		EntityType:      string(enums.CardEntity),
		SubEntityID:     1,
		UserID:          1,
	}

	res, err := Db.NewInsert().Model(&review).Exec(context.Background())
	if err != nil {
		fmt.Println("inserReview-output:err", err)
	}
	fmt.Println("inserReview-output:res", res)
	return err
}

func insertUserCards() error{
	userCards := []models.UserCards{
		{
			CardID:    1,
			UserID:    1,
			SkinID:    1,
			HasReview: false,
		},
		{
			CardID:    1,
			UserID:    1,
			SkinID:    2,
			HasReview: true,
		},
	}
	
	res, err := Db.NewInsert().Model(&userCards).Exec(context.Background())
	if err != nil {
		fmt.Println("inserReview-output:err", err)
	}
	fmt.Println("inserReview-output:res", res)
	return err
}



