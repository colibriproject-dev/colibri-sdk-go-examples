package models

import (
	"uuid"
)

type Student struct {
	ID uuid.UUID `json:"id"`
}
