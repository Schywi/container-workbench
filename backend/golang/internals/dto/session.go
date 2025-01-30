package dto

type Settings struct {
 
}

type Session struct {
    Difficulty   string                           `json:"difficulty" validate:"required,oneof=easy medium hard"`       // Assuming Grade is a custom type and you have custom validation if needed
    UserID     int64   		                      `json:"userId" validate:"required"`     // Validate UUID
}