package dto

import (
	"go_fullstack/internals/models"
    "go_fullstack/internals/enums"
)


type Settings struct {
 
}

type Session struct {
    Cards      []models.ReviewEntitiesID		  `json:"cards" validate:"required,dive"` // Validate each UUID in the slice
    Difficulty enums.Grade                        `json:"difficulty" validate:"required"`       // Assuming Grade is a custom type and you have custom validation if needed
    UserID     int64   		                      `json:"userId" validate:"required"`     // Validate UUID
}