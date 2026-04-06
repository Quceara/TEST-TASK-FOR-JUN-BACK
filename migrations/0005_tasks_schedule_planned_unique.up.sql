CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_unique_schedule_planned
	ON tasks (schedule_id, planned_for_date)
	WHERE schedule_id IS NOT NULL AND planned_for_date IS NOT NULL;
