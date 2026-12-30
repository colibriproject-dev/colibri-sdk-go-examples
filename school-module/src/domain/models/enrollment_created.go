package models

import (
	"time"
	"uuid"

	"github.com/colibriproject-dev/colibri-sdk-go-examples/school-module/src/domain/enums"
)

type EnrollmentCreatedStudent struct {
	ID uuid.UUID `json:"id"`
}

type EnrollmentCreatedCourse struct {
	ID    uuid.UUID `json:"id"`
	Value float64   `json:"value"`
}

type EnrollmentCreated struct {
	Student      EnrollmentCreatedStudent `json:"student"`
	Course       EnrollmentCreatedCourse  `json:"course"`
	Installments uint8                    `json:"installments"`
	Status       enums.EnrollmentStatus   `json:"status"`
	CreatedAt    time.Time                `json:"createdAt"`
}
