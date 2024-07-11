package models

import (
    "time"
    "github.com/uptrace/bun"
)


type Session struct {
    bun.BaseModel `bun:"table:sessions,alias:s"`

    ID          int64   `bun:"id,pk,autoincrement"`
    UserID      int64
    // Need to change it would be and array of {entity and subentityIds}
    Cards       []int64 `bun:"cards,array"` 
    // Grade type
    Difficulty  int       `bun:"difficulty"`      
    CreatedAt   time.Time   `bun:",nullzero,notnull,default:current_timestamp"`

    User *User `bun:"rel:belongs-to,join:user_id=id"`
}