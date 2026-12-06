-- DELETE FROM task_structs WHERE user_id IS NULL;
ALTER TABLE task_structs ALTER COLUMN user_id SET NOT NULL;