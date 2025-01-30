package infra

type UpdateReviewsInput struct {
	EntityType   string `validate:"required,oneof=skins missions"`
	UserID       int64   `validate:"required,gt=0"`
	NextDate     string  
	EntityIDs    []int64 `validate:"required,gt=0,dive,gt=0"`
}



type Repositories struct {
	Card     CardRepository
	Review   ReviewRepository
	Session  SessionRepository
	Mission  MissionRepository
	User     UserRepository
}