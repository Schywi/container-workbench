package models

import (
    "time"

    "github.com/google/uuid"
    "github.com/uptrace/bun"
)

type Grade int

const (
    GradeEasy Grade = 1
	GradeMedium Grade = 2
    GradeHard   Grade = 3
)


type EloValues struct {
    Tiers []string `bun:",array"`
}

type UpdateReviewObject struct {
    Elo       EloGroup
    Division  Division
    TierIndex int
}

type DivisionStage int

const (
    DivisionStageI   DivisionStage = 3
    DivisionStageII  DivisionStage = 2
    DivisionStageIII DivisionStage = 1
    DivisionStageIV  DivisionStage = 0
)

type Division string

const (
    DivisionI   Division = "I"
    DivisionII  Division = "II"
    DivisionIII Division = "III"
    DivisionIV  Division = "IV"
)

type Elo string

const (
    EloBronze   Elo = "Bronze"
    EloSilver   Elo = "Silver"
    EloGold     Elo = "Gold"
    EloPlatinum Elo = "Platinum"
    EloDiamond  Elo = "Diamond"
)

type EloGroup int

const (
    EloGroupBronze   EloGroup = 1
    EloGroupSilver   EloGroup = 2
    EloGroupGold     EloGroup = 3
    EloGroupPlatinum EloGroup = 4
    EloGroupDiamond  EloGroup = 5
)

type Entities string

const (
    CardEntity    Entities = "card"
    ReviewEntity  Entities = "review"
    QuotesEntity  Entities = "quotes"
    SkinsEntity   Entities = "skins"
    MissionEntity Entities = "mission"
    RewardEntity  Entities = "reward"
    SessionEntity Entities = "session"
    UserEntity    Entities = "user"
    UserCardsEntity    Entities = "user_cards"
)


type ReviewEntitiesID struct {
    EntityID   uuid.UUID
    SubEntityID uuid.UUID
}

type Review struct {
    bun.BaseModel `bun:"table:reviews,alias:r"`

    ID               uuid.UUID  `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
    UserID           uuid.UUID  `bun:",nullzero,type:uuid"`
    EntityID         uuid.UUID  `bun:"entity_id,type:uuid"`
    EntityType       Entities     `bun:"entity_type"` // "card" or "mission"
    SubEntityID      uuid.UUID  `bun:"sub_entity_id,type:uuid"` // Optional sub-entity ID
   
    EloGroup         EloGroup   `bun:"elo_group"`
    Elo              Elo        `bun:"elo"`
    Division         Division   `bun:"division"`
    IncorrectAnswers int        `bun:"incorrect_answers"`
    ReviewDates      []string `bun:",array"`
    ChallengeAttempts int        `bun:"challenge_attempts"`
    CreatedAt        time.Time  `bun:",notnull,default:current_timestamp"`
}

// need to add ChallengeAttempts and IncorrectAnswers
func instantiateReviewStruct(userID, entityID uuid.UUID, entityType Entities, subEntityID uuid.UUID) Review {
    return Review{
        UserID:     userID,
        EntityID:   entityID,
        SubEntityID: subEntityID,
        EntityType: entityType,
        EloGroup:   EloGroupBronze, // Replace with your logic to determine EloGroup
        Elo:        EloBronze, // Replace with your logic to determine default Elo
        Division:   DivisionIV, // Replace with your logic to determine default Division
        ReviewDates: []string{time.Now().Format("YYYY-MM-DD")}, // Initialize empty array
        // Other fields can be initialized as needed
    }
}



func CreateReviewsFromEntity(userID uuid.UUID, entityType Entities, data []ReviewEntitiesID) []Review {
    reviews :=  make([]Review,0, len(data))
    for _, item := range data {
        review := instantiateReviewStruct(userID, item.EntityID, entityType, item.SubEntityID)
        reviews = append(reviews, review)
    }
    return reviews
}