package metrics

import (
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("metrics resource not found")
	ErrForbidden   = errors.New("metrics action is not allowed")
	ErrNotEnrolled = errors.New("developer is not enrolled in the course")
)

type DeveloperMetrics struct {
	DeveloperID          string                  `json:"developerId"`
	EnrolledCoursesCount int                     `json:"enrolledCoursesCount"`
	TotalQuizAttempts    int                     `json:"totalQuizAttempts"`
	Courses              []DeveloperCourseMetric `json:"courses"`
}

type DeveloperCourseMetric struct {
	CourseID             string       `json:"courseId"`
	CourseTitle          string       `json:"courseTitle"`
	EnrolledAt           time.Time    `json:"enrolledAt"`
	ProgressAvailable    bool         `json:"progressAvailable"`
	Progress             *float64     `json:"progress"`
	QuizAttempts         int          `json:"quizAttempts"`
	CompletedMaterialIDs []string     `json:"completedMaterialIds"`
	Quizzes              []QuizMetric `json:"quizzes"`
}

type QuizMetric struct {
	QuizID       string   `json:"quizId"`
	QuizName     string   `json:"quizName"`
	Attempts     int      `json:"attempts"`
	BestScore    *float64 `json:"bestScore"`
	AverageScore *float64 `json:"averageScore"`
}

type CourseMetrics struct {
	CourseID          string             `json:"courseId"`
	CourseTitle       string             `json:"courseTitle"`
	TotalEnrolled     int                `json:"totalEnrolled"`
	QuizCount         int                `json:"quizCount"`
	TotalAttempts     int                `json:"totalAttempts"`
	AverageBestScore  *float64           `json:"averageBestScore"`
	ProgressAvailable bool               `json:"progressAvailable"`
	AverageProgress   *float64           `json:"averageProgress"`
	Quizzes           []CourseQuizMetric `json:"quizzes"`
}

type CourseQuizMetric struct {
	QuizID           string   `json:"quizId"`
	QuizName         string   `json:"quizName"`
	Attempts         int      `json:"attempts"`
	AverageScore     *float64 `json:"averageScore"`
	AverageBestScore *float64 `json:"averageBestScore"`
}

type CourseDeveloperPerformance struct {
	CourseID      string                       `json:"courseId"`
	CourseTitle   string                       `json:"courseTitle"`
	TotalEnrolled int                          `json:"totalEnrolled"`
	Developers    []DeveloperPerformanceMetric `json:"developers"`
}

type DeveloperPerformanceMetric struct {
	DeveloperID       string       `json:"developerId"`
	ProgressAvailable bool         `json:"progressAvailable"`
	Progress          *float64     `json:"progress"`
	QuizAttempts      int          `json:"quizAttempts"`
	AverageBestScore  *float64     `json:"averageBestScore"`
	Quizzes           []QuizMetric `json:"quizzes"`
}
