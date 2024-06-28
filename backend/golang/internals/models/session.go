package models

import (
    "time"

    "github.com/google/uuid"
    "github.com/uptrace/bun"
)



type Session struct {
    bun.BaseModel `bun:"table:session,alias:s"`

    ID          uuid.UUID   `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
    Cards       []uuid.UUID `bun:"cards,array,type:uuid"` 
    Difficulty  Grade       `bun:"difficulty"`      
    CreatedAt   time.Time   `bun:",nullzero,notnull,default:current_timestamp"`
}