package database

import "github.com/google/uuid"

type Page struct {
	After *uuid.UUID
	Limit int
}

func (p Page) FetchLimit() int32 {
	return int32(p.Limit + 1)
}
