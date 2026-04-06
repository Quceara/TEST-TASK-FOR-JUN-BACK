CREATE TABLE IF NOT EXISTS create_tasks_date (
	id BIGSERIAL PRIMARY KEY,
	schedule_id BIGINT NOT NULL REFERENCES create_tasks_rules (id) ON DELETE CASCADE,
	run_date DATE NOT NULL,
	UNIQUE (schedule_id, run_date)
);

CREATE INDEX IF NOT EXISTS idx_create_tasks_date_schedule_id ON create_tasks_date (schedule_id);
CREATE INDEX IF NOT EXISTS idx_create_tasks_date_run_date ON create_tasks_date (run_date);
