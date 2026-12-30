package models

import (
	"uuid"

	"github.com/colibriproject-dev/colibri-sdk-go-examples/school-module/src/domain/enums"
)

type EnrollmentUpdateStatus struct {
	StudentID uuid.UUID
	CourseID  uuid.UUID
	Status    enums.EnrollmentStatus
}
