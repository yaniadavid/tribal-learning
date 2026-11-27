package outbound

import (
	"context"
	"tribal-learning/backend/internal/domain/course"
)

type CourseRepository interface {
	List(context.Context) ([]course.Course, error)
	ListEnrolled(context.Context, string) ([]course.Course, error)
	Get(context.Context, string) (course.Course, error)
	Create(context.Context, course.CreateCourse) (course.Course, error)
	Update(context.Context, string, course.UpdateCourse) (course.Course, error)
	AddEditor(context.Context, string, course.Editor) error
	RemoveEditor(context.Context, string, string) error
	CreateModule(context.Context, string, course.CreateModule) (course.Module, error)
	UpdateModule(context.Context, string, course.UpdateModule) (course.Module, error)
	DeleteModule(context.Context, string) error
	CreateMaterial(context.Context, string, course.CreateMaterial) (course.Material, error)
	CourseIDForModule(context.Context, string) (string, error)
	UpdateMaterial(context.Context, string, course.UpdateMaterial) (course.Material, error)
	DeleteMaterial(context.Context, string) error
	Enroll(context.Context, string, string, string) error
}
