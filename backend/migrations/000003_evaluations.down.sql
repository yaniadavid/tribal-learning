DROP TABLE IF EXISTS attempt_answers;
DROP TABLE IF EXISTS quiz_attempts;
DROP TABLE IF EXISTS answer_options;
DROP TABLE IF EXISTS quiz_questions;
DROP TABLE IF EXISTS quizzes;
ALTER TABLE course_modules DROP CONSTRAINT IF EXISTS course_modules_course_id_id_unique;
