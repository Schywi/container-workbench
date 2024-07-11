package infra

type UpdateReviewsInput struct {
	UserID   int64   `validate:"gt=0"`
	Cards    []int64 `validate:"required,gt=0,dive,gt=0"`
	NextDate string  `validate:"required,datetime=2006-01-02"`
	Skins    []int64 `validate:"required,gt=0,dive,gt=0"`
}


type Repositories struct {
	Card   CardRepository
	Review ReviewRepository
}