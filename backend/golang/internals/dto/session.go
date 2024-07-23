package dto

import (
	"go_fullstack/internals/models"
   
)


type Settings struct {
 
}

type Session struct {
    Cards      []models.ReviewEntitiesID		  `json:"cards" validate:"required,dive"` // Validate each UUID in the slice
    Difficulty   string                           `json:"difficulty" validate:"required,oneof=easy medium hard"`       // Assuming Grade is a custom type and you have custom validation if needed
    UserID     int64   		                      `json:"userId" validate:"required"`     // Validate UUID
}