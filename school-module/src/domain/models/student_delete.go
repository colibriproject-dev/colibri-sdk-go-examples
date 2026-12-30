package models

import (
	"uuid"
)

type StudentDelete struct {
	ID uuid.UUID `json:"id"`
}
