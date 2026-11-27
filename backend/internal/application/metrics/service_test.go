package metrics

import (
	"context"
	"testing"
	"time"

	"tribal-learning/backend/internal/domain/course"
	metricsdomain "tribal-learning/backend/internal/domain/metrics"
)

type courseRepositoryStub struct {
	item course.Course
}

func (r *courseRepositoryStub) List(context.Context) ([]course.Course, error) {
	return []course.Course{r.item}, nil
}
func (r *courseRepositoryStub) ListEnrolled(context.Context, string) ([]course.Course, error) {
	return []course.Course{r.item}, nil
}
func (r *courseRepositoryStub) Get(context.Context, string) (course.Course, error) {
	if r.item.ID == "" {
		return course.Course{}, course.ErrNotFound
	}
	return r.item, nil
}
func (r *courseRepositoryStub) Create(context.Context, course.CreateCourse) (course.Course, error) {
	return r.item, nil
}
func (r *courseRepositoryStub) Update(context.Context, string, course.UpdateCourse) (course.Course, error) {
	return r.item, nil
}
func (r *courseRepositoryStub) AddEditor(context.Context, string, course.Editor) error { return nil }
func (r *courseRepositoryStub) RemoveEditor(context.Context, string, string) error     { return nil }
func (r *courseRepositoryStub) CreateModule(context.Context, string, course.CreateModule) (course.Module, error) {
	return course.Module{}, nil
}
func (r *courseRepositoryStub) UpdateModule(context.Context, string, course.UpdateModule) (course.Module, error) {
	return course.Module{}, nil
}
func (r *courseRepositoryStub) DeleteModule(context.Context, string) error { return nil }
func (r *courseRepositoryStub) CreateMaterial(context.Context, string, course.CreateMaterial) (course.Material, error) {
	return course.Material{}, nil
}
func (r *courseRepositoryStub) CourseIDForModule(context.Context, string) (string, error) {
	return r.item.ID, nil
}
func (r *courseRepositoryStub) UpdateMaterial(context.Context, string, course.UpdateMaterial) (course.Material, error) {
	return course.Material{}, nil
}
func (r *courseRepositoryStub) DeleteMaterial(context.Context, string) error { return nil }
func (r *courseRepositoryStub) Enroll(context.Context, string, string, string) error {
	return nil
}

type metricsRepositoryStub struct {
	developer metricsdomain.DeveloperMetrics
	course    metricsdomain.CourseMetrics
	perf      metricsdomain.CourseDeveloperPerformance
	completed bool
}

func (r *metricsRepositoryStub) DeveloperMetrics(context.Context, string) (metricsdomain.DeveloperMetrics, error) {
	return r.developer, nil
}
func (r *metricsRepositoryStub) DeveloperCourseMetrics(context.Context, string, string) (metricsdomain.DeveloperCourseMetric, error) {
	if len(r.developer.Courses) == 0 {
		return metricsdomain.DeveloperCourseMetric{}, nil
	}
	return r.developer.Courses[0], nil
}
func (r *metricsRepositoryStub) CourseMetrics(context.Context, string) (metricsdomain.CourseMetrics, error) {
	return r.course, nil
}
func (r *metricsRepositoryStub) CourseDeveloperPerformance(context.Context, string) (metricsdomain.CourseDeveloperPerformance, error) {
	return r.perf, nil
}
func (r *metricsRepositoryStub) CompleteMaterial(context.Context, string, string, string) error {
	r.completed = true
	return nil
}

func testService() *Service {
	best := 80.0
	average := 70.0
	developer := metricsdomain.DeveloperMetrics{
		DeveloperID:          "developer-1",
		EnrolledCoursesCount: 1,
		TotalQuizAttempts:    3,
		Courses: []metricsdomain.DeveloperCourseMetric{{
			CourseID:          "course-1",
			CourseTitle:       "Go",
			EnrolledAt:        time.Now(),
			ProgressAvailable: false,
			QuizAttempts:      3,
			Quizzes: []metricsdomain.QuizMetric{{
				QuizID:       "quiz-1",
				QuizName:     "Basics",
				Attempts:     3,
				BestScore:    &best,
				AverageScore: &average,
			}},
		}},
	}
	return NewService(
		&courseRepositoryStub{item: course.Course{ID: "course-1", OwnerID: "manager-1"}},
		&metricsRepositoryStub{
			developer: developer,
			course: metricsdomain.CourseMetrics{
				CourseID:          "course-1",
				CourseTitle:       "Go",
				TotalEnrolled:     2,
				QuizCount:         1,
				TotalAttempts:     4,
				AverageBestScore:  &best,
				ProgressAvailable: false,
			},
			perf: metricsdomain.CourseDeveloperPerformance{
				CourseID:      "course-1",
				CourseTitle:   "Go",
				TotalEnrolled: 2,
				Developers: []metricsdomain.DeveloperPerformanceMetric{{
					DeveloperID:       "developer-1",
					QuizAttempts:      3,
					AverageBestScore:  &best,
					ProgressAvailable: false,
				}},
			},
		},
	)
}

func TestDeveloperCanViewOwnMetrics(t *testing.T) {
	service := testService()
	result, err := service.DeveloperMetrics(context.Background(), "developer-1", []string{"developer"}, "developer-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalQuizAttempts != 3 || *result.Courses[0].Quizzes[0].BestScore != 80 {
		t.Fatalf("unexpected metrics: %#v", result)
	}
}

func TestDeveloperCannotViewOtherDeveloperMetrics(t *testing.T) {
	service := testService()
	_, err := service.DeveloperMetrics(context.Background(), "developer-2", []string{"developer"}, "developer-1")
	if err != metricsdomain.ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestManagerCanViewManagedCourseMetrics(t *testing.T) {
	service := testService()
	result, err := service.CourseMetrics(context.Background(), "manager-1", []string{"engineer_manager"}, "course-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalEnrolled != 2 || result.TotalAttempts != 4 || *result.AverageBestScore != 80 {
		t.Fatalf("unexpected course metrics: %#v", result)
	}
}

func TestUnauthorizedManagerCannotViewCourseMetrics(t *testing.T) {
	service := testService()
	_, err := service.CourseMetrics(context.Background(), "manager-2", []string{"engineer_manager"}, "course-1")
	if err != metricsdomain.ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestEnrolledDeveloperCanCompleteMaterial(t *testing.T) {
	repository := &metricsRepositoryStub{developer: metricsdomain.DeveloperMetrics{Courses: []metricsdomain.DeveloperCourseMetric{{CourseID: "course-1"}}}}
	service := NewService(&courseRepositoryStub{item: course.Course{ID: "course-1"}}, repository)
	if err := service.CompleteMaterial(context.Background(), "developer-1", []string{"developer"}, "course-1", "material-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repository.completed {
		t.Fatal("expected material completion to be recorded")
	}
}

func TestManagerCannotCompleteMaterialAsDeveloper(t *testing.T) {
	repository := &metricsRepositoryStub{}
	service := NewService(&courseRepositoryStub{item: course.Course{ID: "course-1"}}, repository)
	if err := service.CompleteMaterial(context.Background(), "manager-1", []string{"engineer_manager"}, "course-1", "material-1"); err != metricsdomain.ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	if repository.completed {
		t.Fatal("unexpected material completion")
	}
}
