package dto

import (
    "github.com/google/uuid"
	"go_fullstack/internals/models"
)


type Settings struct {
 
}

type Session struct {
    Cards      []models.ReviewEntitiesID		  `json:"cards" validate:"required,dive,uuid4"` // Validate each UUID in the slice
    Difficulty models.Grade       `json:"difficulty" validate:"required"`       // Assuming Grade is a custom type and you have custom validation if needed
    UserID     uuid.UUID   		  `json:"userId" validate:"required,uuid4"`     // Validate UUID
}