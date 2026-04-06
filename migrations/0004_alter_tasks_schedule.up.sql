ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS schedule_id BIGINT REFERENCES create_tasks_rules (id) ON DELETE SET NULL,
	ADD COLUMN IF NOT EXISTS planned_for_date DATE;

CREATE INDEX IF NOT EXISTS idx_tasks_schedule_id ON tasks (schedule_id) WHERE schedule_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_tasks_planned_for_date ON tasks (planned_for_date) WHERE planned_for_date IS NOT NULL;
