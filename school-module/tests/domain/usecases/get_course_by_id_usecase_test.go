package usecases

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/colibriproject-dev/colibri-sdk-go-examples/school-module/src/domain/exceptions"
	"github.com/colibriproject-dev/colibri-sdk-go-examples/school-module/src/domain/models"
	"github.com/colibriproject-dev/colibri-sdk-go-examples/school-module/src/domain/usecases"
	repositoriesmock "github.com/colibriproject-dev/colibri-sdk-go-examples/school-module/src/infra/repositories/mock"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestGetCourseByIdUsecase(t *testing.T) {
	t.Run("Should return new get course by id usecase", func(t *testing.T) {
		result := usecases.NewGetCourseByIdUsecase()
		assert.NotNil(t, result)
		assert.NotNil(t, result.CourseRepository)
	})
}

func TestGetCourseByIdUsecase_Execute(t *testing.T) {
	controller := gomock.NewController(t)
	mockCoursesRepository := repositoriesmock.NewMockICoursesRepository(controller)
	financialCalls := 0
	financialModule := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		financialCalls++
		w.WriteHeader(http.StatusOK)
	}))
	defer financialModule.Close()
	t.Setenv("FINANCIAL_MODULE_BASE_URL", financialModule.URL)
	usecase := usecases.NewGetCourseByIdUsecase()
	usecase.CourseRepository = mockCoursesRepository
	defer controller.Finish()

	id := uuid.New()

	t.Run("Should return ErrOnFindCourseById when occurred error in FindById", func(t *testing.T) {
		expected := errors.New(exceptions.ErrOnFindCourseById)
		mockCoursesRepository.EXPECT().FindById(ctx, id).Return(nil, errors.New("mock error in FindById"))

		result, err := usecase.Execute(ctx, id)

		assert.EqualError(t, expected, err.Error())
		assert.Nil(t, result)
	})

	t.Run("Should return ErrCourseNotFound without calling the financial module when return nil in FindById", func(t *testing.T) {
		expected := errors.New(exceptions.ErrCourseNotFound)
		mockCoursesRepository.EXPECT().FindById(ctx, id).Return(nil, nil)

		result, err := usecase.Execute(ctx, id)

		assert.EqualError(t, expected, err.Error())
		assert.Nil(t, result)
		assert.Zero(t, financialCalls)
	})

	t.Run("Should return course", func(t *testing.T) {
		expected := &models.Course{
			ID:        id,
			Name:      "Course name 1",
			Value:     1000,
			CreatedAt: time.Now(),
		}
		mockCoursesRepository.EXPECT().FindById(ctx, id).Return(expected, nil)

		result, err := usecase.Execute(ctx, id)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.EqualValues(t, expected, result)
		assert.Equal(t, 1, financialCalls)
	})
}
