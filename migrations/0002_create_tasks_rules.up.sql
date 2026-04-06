CREATE TABLE IF NOT EXISTS create_tasks_rules (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL CHECK (status IN ('new', 'in_progress', 'done')),
	schedule_type TEXT NOT NULL CHECK (schedule_type IN (
		'daily',
		'monthly',
		'specific_dates',
		'even_days',
		'odd_days'
	)),
	every_n_days INTEGER CHECK (every_n_days IS NULL OR every_n_days >= 1),
	day_of_month SMALLINT CHECK (day_of_month IS NULL OR (day_of_month >= 1 AND day_of_month <= 30)),
	is_active BOOLEAN NOT NULL DEFAULT true,
	start_date DATE NOT NULL,
	end_date DATE,
	last_generated_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

	CONSTRAINT create_tasks_rules_daily_chk CHECK (
		schedule_type <> 'daily' OR (every_n_days IS NOT NULL AND every_n_days >= 1)
	),
	CONSTRAINT create_tasks_rules_monthly_chk CHECK (
		schedule_type <> 'monthly' OR (day_of_month IS NOT NULL AND day_of_month BETWEEN 1 AND 30)
	)
);

CREATE INDEX IF NOT EXISTS idx_create_tasks_rules_active
	ON create_tasks_rules (is_active)
	WHERE is_active = true;
