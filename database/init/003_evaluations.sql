ALTER TABLE course_modules
    ADD CONSTRAINT course_modules_course_id_id_unique UNIQUE (course_id, id);

CREATE TABLE quizzes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL,
    module_id UUID NOT NULL,
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    description TEXT NOT NULL DEFAULT '',
    max_attempts INTEGER NOT NULL CHECK (max_attempts > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (course_id, module_id) REFERENCES course_modules(course_id, id) ON DELETE CASCADE,
    UNIQUE (module_id, name)
);

CREATE TABLE quiz_questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    text TEXT NOT NULL CHECK (length(trim(text)) > 0),
    position INTEGER NOT NULL CHECK (position >= 0),
    points INTEGER NOT NULL CHECK (points > 0),
    UNIQUE (quiz_id, position)
);

CREATE TABLE answer_options (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES quiz_questions(id) ON DELETE CASCADE,
    text TEXT NOT NULL CHECK (length(trim(text)) > 0),
    position INTEGER NOT NULL CHECK (position >= 0),
    is_correct BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (question_id, position)
);

CREATE TABLE quiz_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    developer_id TEXT NOT NULL,
    attempt_number INTEGER NOT NULL CHECK (attempt_number > 0),
    score NUMERIC(5,2) NOT NULL CHECK (score >= 0 AND score <= 100),
    earned_points INTEGER NOT NULL CHECK (earned_points >= 0),
    total_points INTEGER NOT NULL CHECK (total_points > 0),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (quiz_id, developer_id, attempt_number)
);

CREATE TABLE attempt_answers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id UUID NOT NULL REFERENCES quiz_attempts(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES quiz_questions(id) ON DELETE RESTRICT,
    answer_option_id UUID NOT NULL REFERENCES answer_options(id) ON DELETE RESTRICT,
    is_correct BOOLEAN NOT NULL,
    points_awarded INTEGER NOT NULL CHECK (points_awarded >= 0),
    UNIQUE (attempt_id, question_id)
);

CREATE INDEX quizzes_course_idx ON quizzes (course_id);
CREATE INDEX quizzes_module_idx ON quizzes (module_id);
CREATE INDEX quiz_questions_quiz_idx ON quiz_questions (quiz_id, position);
CREATE INDEX answer_options_question_idx ON answer_options (question_id, position);
CREATE INDEX quiz_attempts_developer_idx ON quiz_attempts (developer_id);
CREATE INDEX quiz_attempts_quiz_developer_idx ON quiz_attempts (quiz_id, developer_id);
CREATE INDEX attempt_answers_attempt_idx ON attempt_answers (attempt_id);
