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
    MissionEntity Entities = "mission"
    RewardEntity  Entities = "reward"
    SessionEntity Entities = "session"
    UserEntity    Entities = "user"
)




type Review struct {
    bun.BaseModel `bun:"table:reviews"`

    ID               uuid.UUID  `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
    UserID           uuid.UUID  `bun:",nullzero,type:uuid"`
    EntityID         uuid.UUID  `bun:"entity_id,type:uuid"`
    EntityType       string     `bun:"entity_type"` // "card" or "mission"
    SubEntityID      uuid.UUID  `bun:"sub_entity_id,type:uuid"` // Optional sub-entity ID
   
    EloGroup         EloGroup   `bun:"elo_group"`
    Elo              Elo        `bun:"elo"`
    Division         Division   `bun:"division"`
    IncorrectAnswers int        `bun:"incorrect_answers"`
    ReviewDates      []time.Time `bun:",array"`
    ChallengeAttempts int        `bun:"challenge_attempts"`
    CreatedAt        time.Time  `bun:",notnull,default:current_timestamp"`
}
