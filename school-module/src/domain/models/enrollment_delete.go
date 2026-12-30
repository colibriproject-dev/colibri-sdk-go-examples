package models

import (
	"uuid"
)

type EnrollmentDelete struct {
	StudentID uuid.UUID `form:"studentId" validate:"required"`
	CourseID  uuid.UUID `form:"courseId" validate:"required"`
}
