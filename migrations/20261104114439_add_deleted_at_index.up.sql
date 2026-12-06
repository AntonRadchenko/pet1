CREATE INDEX IF NOT EXISTS idx_task_structs_deleted_at ON task_structs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_user_structs_deleted_at ON user_structs (deleted_at);