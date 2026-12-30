package models

import (
	"uuid"
)

type CourseDelete struct {
	ID uuid.UUID `json:"id"`
}
