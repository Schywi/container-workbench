package models
import (
    "github.com/uptrace/bun"
)
type Todo struct {
	bun.BaseModel `bun:"table:todos,alias:t"`
    Id          int64  `bun:",autoincrement" json:"id,omitempty"`
    Description string `bun:",nullzero" json:"description,omitempty"`
}

type TodoRequest struct {
    Description string `json:"description,omitempty"`
}

type TodoResponse struct {
    ID int64 `json:"id,omitempty"`
}
