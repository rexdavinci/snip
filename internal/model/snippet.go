package model

import "time"

type Snippet struct {
	ID        int64
	Title     string
	Tags      []string
	Language  string
	Body      string
	Encrypted bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
