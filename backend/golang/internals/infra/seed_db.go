package infra

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"time"
	"go_fullstack/internals/models"
	
)

func insertCard() error {
	// Card data
	card := models.Card{
		ID:         uuid.MustParse("6449e0b181eb7373bdbf28c9"),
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
			ID:         uuid.MustParse("648b9ee09afed97260d07a6f"),
			CardID:     card.ID,
			ImageLink:  "https://ddragon.leagueoflegends.com/cdn/img/champion/splash/Ashe_8.jpg",
			FlavorText: "Ashe Coven",
		},
		{
			ID:         uuid.MustParse("648b9eff9afed97260d07a70"),
			CardID:     card.ID,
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
			ID:       uuid.New(),
			CardID:   card.ID,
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
		ID:              uuid.MustParse("6490f586061f11f1ec056b60"),
		EloGroup:        models.EloGroupBronze,
		Elo:             models.EloBronze,
		Division:        models.DivisionIII,
		IncorrectAnswers: 0,
		ReviewDates:     []time.Time{time.Date(2023, 6, 20, 0, 0, 0, 0, time.UTC)},
		ChallengeAttempts: 0,
		CreatedAt:       time.Date(2023, 6, 20, 0, 40, 38, 923000000, time.UTC),
		EntityID:        uuid.MustParse("6449e0b181eb7373bdbf28c9"),
		EntityType:      string(models.CardEntity),
		SubEntityID:     uuid.MustParse("648b9ee09afed97260d07a6f"),
		UserID:          uuid.MustParse("6490f571061f11f1ec056b5f"),
	}

	res, err := Db.NewInsert().Model(&review).Exec(context.Background())
	if err != nil {
		fmt.Println("inserReview-output:err", err)
	}
	fmt.Println("inserReview-output:res", res)
	return err
}

