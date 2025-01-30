 package dto

import (
    "time"

    "github.com/google/uuid"
	"github.com/go-playground/validator/v10"
)

// Define global validator instance
var Validate *validator.Validate

func Init() {
    // Initialize the validator instance
    Validate = validator.New(validator.WithRequiredStructEnabled())
}

type Review struct {

    UserID           uuid.UUID   `json:"userId" validate:"required"`
    EntityID         uuid.UUID   `json:"entityId" validate:"required"`
    EntityType       string      `json:"entityType" validate:"required,oneof=card mission"`
    SubEntityID      uuid.UUID   `json:"subEntityId,omitempty" validate:"omitempty"`
    EloGroup         int         `json:"eloGroup" validate:"required"`
    Elo              string      `json:"elo" validate:"required"`
    Division         string      `json:"division" validate:"required"`
    IncorrectAnswers int         `json:"incorrectAnswers" validate:"gte=0"`
    ReviewDates      []time.Time `json:"reviewDates" validate:"required,dive,gte"`
    ChallengeAttempts int        `json:"challengeAttempts" validate:"gte=0"`
}

 