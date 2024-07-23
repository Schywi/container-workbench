package models

import (
	"time"
	"log"

	"github.com/uptrace/bun"
    
    "go_fullstack/internals/enums"
)


type ReviewEntitiesID struct {
    EntityID    int64
    SubEntityID int64
}

type ReviewEntitiesIDs struct {
    EntityIDs    []int64
    SubEntityIDs []int64
    UserCards    []UserCards
}

// Used to as reviews table and to validate reviews from database
type Review struct {
    bun.BaseModel     `bun:"table:reviews,alias:r"`

    ID                int64        `bun:"id,pk,autoincrement"`
    UserID            int64        `bun:"user_id,notnull"                    validate:"required"`
    EntityID          int64        `bun:"entity_id"                          validate:"required"`
    // Entities=  "cards" or "missions"
    EntityType        string       `bun:"entity_type"                        validate:"required,oneof=cards missions"`
    // Subentity "skins" or tasks
    SubEntityID       int64        `bun:"sub_entity_id"                      validate:"required"`                     
   
    // EloGroup type
    EloGroup          int          `bun:"elo_group"                          validate:"required,oneof=1 2 3 4 5,lte=5"`
    // Elo type
    Elo               string       `bun:"elo"                                validate:"required,oneof=Bronze Silver Gold Platinum Diamond"`
    Division          string       `bun:"division"                           validate:"required,oneof=I II III IV"`
    IncorrectAnswers  int          `bun:"incorrect_answers"`
    ReviewDates       []string     `bun:",array"                             validate:"required,min=1,dive,datetime=2006-01-02"`
    ChallengeAttempts int          `bun:"challenge_attempts"                 `
    CreatedAt         time.Time    `bun:",notnull,default:current_timestamp"` 
   
    User *User `bun:"rel:belongs-to,join:user_id=id"`
}

type Reviews struct {
    Reviews  []Review `validate:"required,min=1,dive"`
}


// need to add ChallengeAttempts and IncorrectAnswers
func InstantiateReviewStruct(userID, entityID int64, entityType string, subEntityID int64, eloGroup int, elo string, division string , reviewDates []string) Review {
    log.Print("InstantiateReviewStruct-input", userID)
    return Review{
        UserID:     userID,
        EntityID:   entityID,
        SubEntityID: subEntityID,
        EntityType: entityType,
        EloGroup:   eloGroup, // Replace with your logic to determine EloGroup
        Elo:  elo, // Replace with your logic to determine default Elo
        Division:   division, // Replace with your logic to determine default Division
        ReviewDates:  reviewDates, // Initialize empty array
        // Other fields can be initialized as needed
    }

}



func CreateReviewsFromEntityIfNotExist(userID int64, entityType string, data []ReviewEntitiesID) []Review {
    log.Print("CreateReviewsFromEntityIfNotExist-input", userID, entityType , data)
    reviews :=  make([]Review,0, len(data))
    today := []string{time.Now().Format("2006-01-02")}
    for _, item := range data {
        review := InstantiateReviewStruct(
            userID, item.EntityID, entityType, 
            item.SubEntityID, enums.EloGroupBronze,
            enums.EloBronze , enums.DivisionIV,
            today,
        )
        reviews = append(reviews, review)
    }
    log.Print("CreateReviewsFromEntityIfNotExist-output", reviews)
    return reviews
}


