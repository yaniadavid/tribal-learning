CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE courses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL CHECK (length(trim(title)) > 0),
    description TEXT NOT NULL DEFAULT '',
    owner_id TEXT NOT NULL,
    available_for_enrollment BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE course_editors (
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('administrator', 'engineer_manager')),
    PRIMARY KEY (course_id, user_id)
);

CREATE TABLE course_modules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK (length(trim(title)) > 0),
    position INTEGER NOT NULL CHECK (position >= 0),
    UNIQUE (course_id, position)
);

CREATE TABLE course_materials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id UUID NOT NULL REFERENCES course_modules(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK (length(trim(title)) > 0),
    kind TEXT NOT NULL CHECK (length(trim(kind)) > 0),
    url TEXT NOT NULL CHECK (length(trim(url)) > 0),
    position INTEGER NOT NULL CHECK (position >= 0),
    UNIQUE (module_id, position)
);

CREATE TABLE course_enrollments (
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    developer_id TEXT NOT NULL,
    source TEXT NOT NULL CHECK (source IN ('manual', 'self')),
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (course_id, developer_id)
);

CREATE INDEX course_enrollments_developer_idx ON course_enrollments (developer_id);
CREATE INDEX course_modules_course_idx ON course_modules (course_id, position);
CREATE INDEX course_materials_module_idx ON course_materials (module_id, position);