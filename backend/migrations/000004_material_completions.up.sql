CREATE TABLE IF NOT EXISTS material_completions (
    material_id UUID NOT NULL REFERENCES course_materials(id) ON DELETE CASCADE,
    developer_id TEXT NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (material_id, developer_id)
);

CREATE INDEX IF NOT EXISTS material_completions_developer_idx ON material_completions (developer_id);
