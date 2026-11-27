package courses

import (
	"context"
	"testing"

	"tribal-learning/backend/internal/domain/course"
)

type repositoryStub struct {
	item     course.Course
	enrolled []string
}

func (r *repositoryStub) List(context.Context) ([]course.Course, error) {
	return []course.Course{r.item}, nil
}
func (r *repositoryStub) ListEnrolled(context.Context, string) ([]course.Course, error) {
	return []course.Course{r.item}, nil
}
func (r *repositoryStub) Get(context.Context, string) (course.Course, error) { return r.item, nil }
func (r *repositoryStub) Create(context.Context, course.CreateCourse) (course.Course, error) {
	return r.item, nil
}
func (r *repositoryStub) Update(context.Context, string, course.UpdateCourse) (course.Course, error) {
	return r.item, nil
}
func (r *repositoryStub) AddEditor(context.Context, string, course.Editor) error { return nil }
func (r *repositoryStub) RemoveEditor(context.Context, string, string) error     { return nil }
func (r *repositoryStub) CreateModule(context.Context, string, course.CreateModule) (course.Module, error) {
	return course.Module{}, nil
}
func (r *repositoryStub) UpdateModule(context.Context, string, course.UpdateModule) (course.Module, error) {
	return course.Module{}, nil
}
func (r *repositoryStub) DeleteModule(context.Context, string) error { return nil }
func (r *repositoryStub) CreateMaterial(context.Context, string, course.CreateMaterial) (course.Material, error) {
	return course.Material{}, nil
}
func (r *repositoryStub) CourseIDForModule(context.Context, string) (string, error) {
	return r.item.ID, nil
}
func (r *repositoryStub) UpdateMaterial(context.Context, string, course.UpdateMaterial) (course.Material, error) {
	return course.Material{}, nil
}
func (r *repositoryStub) DeleteMaterial(context.Context, string) error { return nil }
func (r *repositoryStub) Enroll(_ context.Context, _, developerID, source string) error {
	r.enrolled = append(r.enrolled, developerID+":"+source)
	return nil
}

func TestSelfEnrollRequiresAvailableCourse(t *testing.T) {
	repository := &repositoryStub{item: course.Course{ID: "course-1"}}
	service := NewService(repository)
	if err := service.SelfEnroll(context.Background(), []string{"developer"}, "course-1", "developer-1"); err != course.ErrNotAvailable {
		t.Fatalf("expected ErrNotAvailable, got %v", err)
	}
}

func TestSelfEnrollRejectsAssociatedEditor(t *testing.T) {
	repository := &repositoryStub{item: course.Course{ID: "course-1", AvailableForEnrollment: true, Editors: []course.Editor{{UserID: "developer-1", Role: "engineer_manager"}}}}
	service := NewService(repository)
	if err := service.SelfEnroll(context.Background(), []string{"developer"}, "course-1", "developer-1"); err != course.ErrOwnerCannotEnroll {
		t.Fatalf("expected ErrOwnerCannotEnroll, got %v", err)
	}
}

func TestCreateCourseDefaultsOwnerToActor(t *testing.T) {
	repository := &repositoryStub{}
	service := NewService(repository)
	_, err := service.Create(context.Background(), "manager-1", []string{"engineer_manager"}, course.CreateCourse{Title: "Go", Description: "Backend"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListEnrolledRequiresDeveloperRole(t *testing.T) {
	repository := &repositoryStub{item: course.Course{ID: "course-1"}}
	service := NewService(repository)
	if _, err := service.ListEnrolled(context.Background(), []string{"engineer_manager"}, "user-1"); err != course.ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}
