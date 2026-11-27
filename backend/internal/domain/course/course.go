package course

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidCourse     = errors.New("invalid course")
	ErrInvalidModule     = errors.New("invalid module")
	ErrInvalidMaterial   = errors.New("invalid material")
	ErrNotFound          = errors.New("course resource not found")
	ErrForbidden         = errors.New("course action is not allowed")
	ErrAlreadyEnrolled   = errors.New("developer is already enrolled")
	ErrNotAvailable      = errors.New("course is not available for self-enrollment")
	ErrOwnerCannotEnroll = errors.New("course owners and editors cannot enroll as students")
)

type Course struct {
	ID                     string    `json:"id"`
	Title                  string    `json:"title"`
	Description            string    `json:"description"`
	OwnerID                string    `json:"ownerId"`
	AvailableForEnrollment bool      `json:"availableForEnrollment"`
	Editors                []Editor  `json:"editors"`
	Modules                []Module  `json:"modules"`
	CreatedAt              time.Time `json:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt"`
}
type Editor struct {
	UserID string `json:"userId"`
	Role   string `json:"role"`
}
type Module struct {
	ID        string     `json:"id"`
	CourseID  string     `json:"courseId"`
	Title     string     `json:"title"`
	Position  int        `json:"position"`
	Materials []Material `json:"materials"`
}
type Material struct {
	ID       string `json:"id"`
	ModuleID string `json:"moduleId"`
	Title    string `json:"title"`
	Kind     string `json:"kind"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

type CreateCourse struct {
	Title                  string `json:"title"`
	Description            string `json:"description"`
	OwnerID                string `json:"ownerId"`
	AvailableForEnrollment bool   `json:"availableForEnrollment"`
}
type UpdateCourse struct {
	Title                  *string `json:"title"`
	Description            *string `json:"description"`
	AvailableForEnrollment *bool   `json:"availableForEnrollment"`
}
type CreateModule struct {
	Title    string `json:"title"`
	Position int    `json:"position"`
}
type UpdateModule struct {
	Title    *string `json:"title"`
	Position *int    `json:"position"`
}
type CreateMaterial struct {
	Title    string `json:"title"`
	Kind     string `json:"kind"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}
type UpdateMaterial struct {
	Title    *string `json:"title"`
	Kind     *string `json:"kind"`
	URL      *string `json:"url"`
	Position *int    `json:"position"`
}

func ValidateCreateCourse(input CreateCourse) error {
	if strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.OwnerID) == "" {
		return ErrInvalidCourse
	}
	return nil
}
func ValidateCreateModule(input CreateModule) error {
	if strings.TrimSpace(input.Title) == "" || input.Position < 0 {
		return ErrInvalidModule
	}
	return nil
}
func ValidateCreateMaterial(input CreateMaterial) error {
	if strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.Kind) == "" || strings.TrimSpace(input.URL) == "" || input.Position < 0 {
		return ErrInvalidMaterial
	}
	return nil
}
func (c Course) IsAssociated(userID string) bool {
	if c.OwnerID == userID {
		return true
	}
	for _, editor := range c.Editors {
		if editor.UserID == userID {
			return true
		}
	}
	return false
}
func HasRole(roles []string, expected string) bool {
	for _, role := range roles {
		normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(role), " ", "_"))
		if normalized == expected {
			return true
		}
	}
	return false
}
