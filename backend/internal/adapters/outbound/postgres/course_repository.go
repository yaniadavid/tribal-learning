package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tribal-learning/backend/internal/domain/course"
)

type CourseRepository struct{ db *Pool }

func NewCourseRepository(db *Pool) *CourseRepository { return &CourseRepository{db: db} }

func (r *CourseRepository) List(ctx context.Context) ([]course.Course, error) {
	rows, err := r.db.Raw().Query(ctx, `SELECT id, title, description, owner_id, available_for_enrollment, created_at, updated_at FROM courses ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []course.Course{}
	for rows.Next() {
		var item course.Course
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.OwnerID, &item.AvailableForEnrollment, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		if err := r.loadRelations(ctx, &item); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *CourseRepository) ListEnrolled(ctx context.Context, developerID string) ([]course.Course, error) {
	rows, err := r.db.Raw().Query(ctx, `
		SELECT c.id, c.title, c.description, c.owner_id, c.available_for_enrollment, c.created_at, c.updated_at
		FROM courses c
		JOIN course_enrollments e ON e.course_id = c.id
		WHERE e.developer_id = $1
		ORDER BY e.enrolled_at DESC`, developerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []course.Course{}
	for rows.Next() {
		var item course.Course
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.OwnerID, &item.AvailableForEnrollment, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		if err := r.loadRelations(ctx, &item); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *CourseRepository) Get(ctx context.Context, id string) (course.Course, error) {
	var item course.Course
	err := r.db.Raw().QueryRow(ctx, `SELECT id, title, description, owner_id, available_for_enrollment, created_at, updated_at FROM courses WHERE id = $1`, id).Scan(&item.ID, &item.Title, &item.Description, &item.OwnerID, &item.AvailableForEnrollment, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, course.ErrNotFound
	}
	if err != nil {
		return item, err
	}
	if err := r.loadRelations(ctx, &item); err != nil {
		return item, err
	}
	return item, nil
}

func (r *CourseRepository) loadRelations(ctx context.Context, item *course.Course) error {
	item.Editors = []course.Editor{}
	item.Modules = []course.Module{}
	rows, err := r.db.Raw().Query(ctx, `SELECT user_id, role FROM course_editors WHERE course_id = $1 ORDER BY user_id`, item.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var editor course.Editor
		if err := rows.Scan(&editor.UserID, &editor.Role); err != nil {
			return err
		}
		item.Editors = append(item.Editors, editor)
	}
	moduleRows, err := r.db.Raw().Query(ctx, `SELECT id, title, position FROM course_modules WHERE course_id = $1 ORDER BY position`, item.ID)
	if err != nil {
		return err
	}
	defer moduleRows.Close()
	for moduleRows.Next() {
		var module course.Module
		module.CourseID = item.ID
		module.Materials = []course.Material{}
		if err := moduleRows.Scan(&module.ID, &module.Title, &module.Position); err != nil {
			return err
		}
		materialRows, err := r.db.Raw().Query(ctx, `SELECT id, title, kind, url, position FROM course_materials WHERE module_id = $1 ORDER BY position`, module.ID)
		if err != nil {
			return err
		}
		for materialRows.Next() {
			var material course.Material
			material.ModuleID = module.ID
			if err := materialRows.Scan(&material.ID, &material.Title, &material.Kind, &material.URL, &material.Position); err != nil {
				materialRows.Close()
				return err
			}
			module.Materials = append(module.Materials, material)
		}
		materialRows.Close()
		if err := materialRows.Err(); err != nil {
			return err
		}
		item.Modules = append(item.Modules, module)
	}
	return moduleRows.Err()
}

func (r *CourseRepository) Create(ctx context.Context, input course.CreateCourse) (course.Course, error) {
	var item course.Course
	err := r.db.Raw().QueryRow(ctx, `INSERT INTO courses (title, description, owner_id, available_for_enrollment) VALUES ($1, $2, $3, $4) RETURNING id, title, description, owner_id, available_for_enrollment, created_at, updated_at`, input.Title, input.Description, input.OwnerID, input.AvailableForEnrollment).Scan(&item.ID, &item.Title, &item.Description, &item.OwnerID, &item.AvailableForEnrollment, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}
func (r *CourseRepository) Update(ctx context.Context, id string, input course.UpdateCourse) (course.Course, error) {
	current, err := r.Get(ctx, id)
	if err != nil {
		return current, err
	}
	if input.Title != nil {
		current.Title = *input.Title
	}
	if input.Description != nil {
		current.Description = *input.Description
	}
	if input.AvailableForEnrollment != nil {
		current.AvailableForEnrollment = *input.AvailableForEnrollment
	}
	err = r.db.Raw().QueryRow(ctx, `UPDATE courses SET title = $2, description = $3, available_for_enrollment = $4, updated_at = now() WHERE id = $1 RETURNING id, title, description, owner_id, available_for_enrollment, created_at, updated_at`, id, current.Title, current.Description, current.AvailableForEnrollment).Scan(&current.ID, &current.Title, &current.Description, &current.OwnerID, &current.AvailableForEnrollment, &current.CreatedAt, &current.UpdatedAt)
	return current, err
}
func (r *CourseRepository) AddEditor(ctx context.Context, courseID string, editor course.Editor) error {
	_, err := r.db.Raw().Exec(ctx, `INSERT INTO course_editors (course_id, user_id, role) VALUES ($1, $2, $3) ON CONFLICT (course_id, user_id) DO UPDATE SET role = EXCLUDED.role`, courseID, editor.UserID, editor.Role)
	return err
}
func (r *CourseRepository) RemoveEditor(ctx context.Context, courseID, userID string) error {
	_, err := r.db.Raw().Exec(ctx, `DELETE FROM course_editors WHERE course_id = $1 AND user_id = $2`, courseID, userID)
	return err
}
func (r *CourseRepository) CreateModule(ctx context.Context, courseID string, input course.CreateModule) (course.Module, error) {
	var item course.Module
	item.CourseID = courseID
	err := r.db.Raw().QueryRow(ctx, `INSERT INTO course_modules (course_id, title, position) VALUES ($1, $2, $3) RETURNING id, title, position`, courseID, input.Title, input.Position).Scan(&item.ID, &item.Title, &item.Position)
	return item, mapConstraintError(err, course.ErrInvalidModule)
}
func (r *CourseRepository) UpdateModule(ctx context.Context, id string, input course.UpdateModule) (course.Module, error) {
	var current course.Module
	err := r.db.Raw().QueryRow(ctx, `SELECT id, course_id, title, position FROM course_modules WHERE id = $1`, id).Scan(&current.ID, &current.CourseID, &current.Title, &current.Position)
	if errors.Is(err, pgx.ErrNoRows) {
		return current, course.ErrNotFound
	}
	if err != nil {
		return current, err
	}
	if input.Title != nil {
		current.Title = *input.Title
	}
	if input.Position != nil {
		current.Position = *input.Position
	}
	err = r.db.Raw().QueryRow(ctx, `UPDATE course_modules SET title = $2, position = $3 WHERE id = $1 RETURNING id, course_id, title, position`, id, current.Title, current.Position).Scan(&current.ID, &current.CourseID, &current.Title, &current.Position)
	return current, mapConstraintError(err, course.ErrInvalidModule)
}
func (r *CourseRepository) DeleteModule(ctx context.Context, id string) error {
	_, err := r.db.Raw().Exec(ctx, `DELETE FROM course_modules WHERE id = $1`, id)
	return err
}
func (r *CourseRepository) CreateMaterial(ctx context.Context, moduleID string, input course.CreateMaterial) (course.Material, error) {
	var item course.Material
	item.ModuleID = moduleID
	err := r.db.Raw().QueryRow(ctx, `INSERT INTO course_materials (module_id, title, kind, url, position) VALUES ($1, $2, $3, $4, $5) RETURNING id, title, kind, url, position`, moduleID, input.Title, input.Kind, input.URL, input.Position).Scan(&item.ID, &item.Title, &item.Kind, &item.URL, &item.Position)
	return item, mapConstraintError(err, course.ErrInvalidMaterial)
}

func (r *CourseRepository) CourseIDForModule(ctx context.Context, moduleID string) (string, error) {
	var courseID string
	err := r.db.Raw().QueryRow(ctx, `SELECT course_id FROM course_modules WHERE id = $1`, moduleID).Scan(&courseID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", course.ErrNotFound
	}
	return courseID, err
}
func (r *CourseRepository) UpdateMaterial(ctx context.Context, id string, input course.UpdateMaterial) (course.Material, error) {
	var current course.Material
	err := r.db.Raw().QueryRow(ctx, `SELECT id, module_id, title, kind, url, position FROM course_materials WHERE id = $1`, id).Scan(&current.ID, &current.ModuleID, &current.Title, &current.Kind, &current.URL, &current.Position)
	if errors.Is(err, pgx.ErrNoRows) {
		return current, course.ErrNotFound
	}
	if err != nil {
		return current, err
	}
	if input.Title != nil {
		current.Title = *input.Title
	}
	if input.Kind != nil {
		current.Kind = *input.Kind
	}
	if input.URL != nil {
		current.URL = *input.URL
	}
	if input.Position != nil {
		current.Position = *input.Position
	}
	err = r.db.Raw().QueryRow(ctx, `UPDATE course_materials SET title = $2, kind = $3, url = $4, position = $5 WHERE id = $1 RETURNING id, module_id, title, kind, url, position`, id, current.Title, current.Kind, current.URL, current.Position).Scan(&current.ID, &current.ModuleID, &current.Title, &current.Kind, &current.URL, &current.Position)
	return current, mapConstraintError(err, course.ErrInvalidMaterial)
}
func (r *CourseRepository) DeleteMaterial(ctx context.Context, id string) error {
	_, err := r.db.Raw().Exec(ctx, `DELETE FROM course_materials WHERE id = $1`, id)
	return err
}
func (r *CourseRepository) Enroll(ctx context.Context, courseID, developerID, source string) error {
	if developerID == "" {
		return course.ErrInvalidCourse
	}
	_, err := r.db.Raw().Exec(ctx, `INSERT INTO course_enrollments (course_id, developer_id, source) VALUES ($1, $2, $3)`, courseID, developerID, source)
	var constraint *pgconn.PgError
	if errors.As(err, &constraint) && constraint.Code == "23505" {
		return course.ErrAlreadyEnrolled
	}
	return err
}
func mapConstraintError(err error, domainErr error) error {
	if err == nil {
		return nil
	}
	var constraint *pgconn.PgError
	if errors.As(err, &constraint) && constraint.Code == "23505" {
		return domainErr
	}
	return fmt.Errorf("repository: %w", err)
}
