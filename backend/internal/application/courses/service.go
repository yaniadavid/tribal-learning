package courses

import (
	"context"
	"tribal-learning/backend/internal/domain/course"
	"tribal-learning/backend/internal/ports/outbound"
)

type Service struct{ repository outbound.CourseRepository }

func NewService(repository outbound.CourseRepository) *Service {
	return &Service{repository: repository}
}
func (s *Service) List(ctx context.Context) ([]course.Course, error) { return s.repository.List(ctx) }
func (s *Service) ListEnrolled(ctx context.Context, roles []string, developerID string) ([]course.Course, error) {
	if !course.HasRole(roles, "developer") {
		return nil, course.ErrForbidden
	}
	return s.repository.ListEnrolled(ctx, developerID)
}
func (s *Service) Get(ctx context.Context, id string) (course.Course, error) {
	return s.repository.Get(ctx, id)
}
func (s *Service) canEdit(ctx context.Context, actorID string, roles []string, id string) (course.Course, error) {
	item, err := s.repository.Get(ctx, id)
	if err != nil {
		return item, err
	}
	if !course.HasRole(roles, "administrator") && !item.IsAssociated(actorID) {
		return item, course.ErrForbidden
	}
	return item, nil
}
func (s *Service) Create(ctx context.Context, actorID string, roles []string, input course.CreateCourse) (course.Course, error) {
	if !course.HasRole(roles, "administrator") && !course.HasRole(roles, "engineer_manager") {
		return course.Course{}, course.ErrForbidden
	}
	if input.OwnerID == "" {
		input.OwnerID = actorID
	}
	if input.OwnerID != actorID && !course.HasRole(roles, "administrator") {
		return course.Course{}, course.ErrForbidden
	}
	if err := course.ValidateCreateCourse(input); err != nil {
		return course.Course{}, err
	}
	return s.repository.Create(ctx, input)
}
func (s *Service) Update(ctx context.Context, actorID string, roles []string, id string, input course.UpdateCourse) (course.Course, error) {
	if _, err := s.canEdit(ctx, actorID, roles, id); err != nil {
		return course.Course{}, err
	}
	return s.repository.Update(ctx, id, input)
}
func (s *Service) AddEditor(ctx context.Context, actorID string, roles []string, id string, editor course.Editor) error {
	if _, err := s.canEdit(ctx, actorID, roles, id); err != nil {
		return err
	}
	if editor.UserID == "" || (editor.Role != "administrator" && editor.Role != "engineer_manager") {
		return course.ErrForbidden
	}
	return s.repository.AddEditor(ctx, id, editor)
}
func (s *Service) RemoveEditor(ctx context.Context, actorID string, roles []string, id, userID string) error {
	if _, err := s.canEdit(ctx, actorID, roles, id); err != nil {
		return err
	}
	return s.repository.RemoveEditor(ctx, id, userID)
}
func (s *Service) CreateModule(ctx context.Context, actorID string, roles []string, id string, input course.CreateModule) (course.Module, error) {
	if _, err := s.canEdit(ctx, actorID, roles, id); err != nil {
		return course.Module{}, err
	}
	if err := course.ValidateCreateModule(input); err != nil {
		return course.Module{}, err
	}
	return s.repository.CreateModule(ctx, id, input)
}
func (s *Service) UpdateModule(ctx context.Context, actorID string, roles []string, courseID, moduleID string, input course.UpdateModule) (course.Module, error) {
	if !course.HasRole(roles, "administrator") && !course.HasRole(roles, "engineer_manager") {
		return course.Module{}, course.ErrForbidden
	}
	if _, err := s.canEdit(ctx, actorID, roles, courseID); err != nil {
		return course.Module{}, err
	}
	return s.repository.UpdateModule(ctx, moduleID, input)
}
func (s *Service) DeleteModule(ctx context.Context, actorID string, roles []string, courseID, id string) error {
	if _, err := s.canEdit(ctx, actorID, roles, courseID); err != nil {
		return err
	}
	return s.repository.DeleteModule(ctx, id)
}
func (s *Service) CreateMaterial(ctx context.Context, actorID string, roles []string, moduleID string, input course.CreateMaterial) (course.Material, error) {
	courseID, err := s.repository.CourseIDForModule(ctx, moduleID)
	if err != nil {
		return course.Material{}, err
	}
	if _, err := s.canEdit(ctx, actorID, roles, courseID); err != nil {
		return course.Material{}, err
	}
	if err := course.ValidateCreateMaterial(input); err != nil {
		return course.Material{}, err
	}
	return s.repository.CreateMaterial(ctx, moduleID, input)
}
func (s *Service) UpdateMaterial(ctx context.Context, actorID string, roles []string, moduleID, materialID string, input course.UpdateMaterial) (course.Material, error) {
	courseID, err := s.repository.CourseIDForModule(ctx, moduleID)
	if err != nil {
		return course.Material{}, err
	}
	if _, err := s.canEdit(ctx, actorID, roles, courseID); err != nil {
		return course.Material{}, err
	}
	return s.repository.UpdateMaterial(ctx, materialID, input)
}
func (s *Service) DeleteMaterial(ctx context.Context, actorID string, roles []string, moduleID, id string) error {
	courseID, err := s.repository.CourseIDForModule(ctx, moduleID)
	if err != nil {
		return err
	}
	if _, err := s.canEdit(ctx, actorID, roles, courseID); err != nil {
		return err
	}
	return s.repository.DeleteMaterial(ctx, id)
}
func (s *Service) EnrollDeveloper(ctx context.Context, actorID string, roles []string, courseID, developerID string) error {
	if !course.HasRole(roles, "administrator") && !course.HasRole(roles, "engineer_manager") {
		return course.ErrForbidden
	}
	item, err := s.repository.Get(ctx, courseID)
	if err != nil {
		return err
	}
	if item.IsAssociated(developerID) {
		return course.ErrOwnerCannotEnroll
	}
	return s.repository.Enroll(ctx, courseID, developerID, "manual")
}
func (s *Service) SelfEnroll(ctx context.Context, roles []string, courseID, developerID string) error {
	if !course.HasRole(roles, "developer") {
		return course.ErrForbidden
	}
	item, err := s.repository.Get(ctx, courseID)
	if err != nil {
		return err
	}
	if !item.AvailableForEnrollment {
		return course.ErrNotAvailable
	}
	if item.IsAssociated(developerID) {
		return course.ErrOwnerCannotEnroll
	}
	return s.repository.Enroll(ctx, courseID, developerID, "self")
}
