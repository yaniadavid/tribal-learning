package inbound

import (
	"context"
	"tribal-learning/backend/internal/domain/course"
)

type CourseUseCase interface {
	List(context.Context) ([]course.Course, error)
	ListEnrolled(context.Context, []string, string) ([]course.Course, error)
	Get(context.Context, string) (course.Course, error)
	Create(context.Context, string, []string, course.CreateCourse) (course.Course, error)
	Update(context.Context, string, []string, string, course.UpdateCourse) (course.Course, error)
	AddEditor(context.Context, string, []string, string, course.Editor) error
	RemoveEditor(context.Context, string, []string, string, string) error
	CreateModule(context.Context, string, []string, string, course.CreateModule) (course.Module, error)
	UpdateModule(context.Context, string, []string, string, string, course.UpdateModule) (course.Module, error)
	DeleteModule(context.Context, string, []string, string, string) error
	CreateMaterial(context.Context, string, []string, string, course.CreateMaterial) (course.Material, error)
	UpdateMaterial(context.Context, string, []string, string, string, course.UpdateMaterial) (course.Material, error)
	DeleteMaterial(context.Context, string, []string, string, string) error
	EnrollDeveloper(context.Context, string, []string, string, string) error
	SelfEnroll(context.Context, []string, string, string) error
}
