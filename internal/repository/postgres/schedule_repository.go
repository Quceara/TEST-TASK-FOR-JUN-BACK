package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
)

type ScheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{pool: pool}
}

func (r *ScheduleRepository) Create(ctx context.Context, sch *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const q = `
		INSERT INTO create_tasks_rules (
			title, description, status, schedule_type, every_n_days, day_of_month,
			is_active, start_date, end_date, last_generated_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9::date, $10, $11, $12)
		RETURNING id, title, description, status, schedule_type, every_n_days, day_of_month,
			is_active, start_date, end_date, last_generated_at, created_at, updated_at
	`

	row := tx.QueryRow(ctx, q,
		sch.Title,
		sch.Description,
		sch.Status,
		string(sch.ScheduleType),
		nullInt(sch.EveryNDays),
		nullSmallInt(sch.DayOfMonth),
		sch.IsActive,
		sch.StartDate,
		nullTimePtr(sch.EndDate),
		nullTimePtr(sch.LastGeneratedAt),
		sch.CreatedAt,
		sch.UpdatedAt,
	)

	created, err := scanScheduleRow(row)
	if err != nil {
		return nil, err
	}

	if sch.ScheduleType == scheduledomain.TypeSpecificDates && len(sch.SpecificDates) > 0 {
		if err := insertScheduleDates(ctx, tx, created.ID, sch.SpecificDates); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	created.SpecificDates = sch.SpecificDates
	if sch.ScheduleType == scheduledomain.TypeSpecificDates {
		dates, err := r.loadDatesForSchedule(ctx, r.pool, created.ID)
		if err != nil {
			return nil, err
		}
		created.SpecificDates = dates
	}

	return created, nil
}

func (r *ScheduleRepository) Update(ctx context.Context, sch *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const q = `
		UPDATE create_tasks_rules
		SET title = $1,
			description = $2,
			status = $3,
			schedule_type = $4,
			every_n_days = $5,
			day_of_month = $6,
			is_active = $7,
			start_date = $8::date,
			end_date = $9::date,
			last_generated_at = $10,
			updated_at = $11
		WHERE id = $12
		RETURNING id, title, description, status, schedule_type, every_n_days, day_of_month,
			is_active, start_date, end_date, last_generated_at, created_at, updated_at
	`

	row := tx.QueryRow(ctx, q,
		sch.Title,
		sch.Description,
		sch.Status,
		string(sch.ScheduleType),
		nullInt(sch.EveryNDays),
		nullSmallInt(sch.DayOfMonth),
		sch.IsActive,
		sch.StartDate,
		nullTimePtr(sch.EndDate),
		nullTimePtr(sch.LastGeneratedAt),
		sch.UpdatedAt,
		sch.ID,
	)

	updated, err := scanScheduleRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduledomain.ErrNotFound
		}

		return nil, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM create_tasks_date WHERE schedule_id = $1`, sch.ID); err != nil {
		return nil, err
	}

	if sch.ScheduleType == scheduledomain.TypeSpecificDates && len(sch.SpecificDates) > 0 {
		if err := insertScheduleDates(ctx, tx, sch.ID, sch.SpecificDates); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	if sch.ScheduleType == scheduledomain.TypeSpecificDates {
		dates, err := r.loadDatesForSchedule(ctx, r.pool, sch.ID)
		if err != nil {
			return nil, err
		}
		updated.SpecificDates = dates
	}

	return updated, nil
}

func (r *ScheduleRepository) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM create_tasks_rules WHERE id = $1`

	result, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return scheduledomain.ErrNotFound
	}

	return nil
}

func (r *ScheduleRepository) List(ctx context.Context) ([]scheduledomain.Schedule, error) {
	const q = `
		SELECT id, title, description, status, schedule_type, every_n_days, day_of_month,
			is_active, start_date, end_date, last_generated_at, created_at, updated_at
		FROM create_tasks_rules
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]scheduledomain.Schedule, 0)
	idsForDates := make([]int64, 0)

	for rows.Next() {
		sch, err := scanScheduleRows(rows)
		if err != nil {
			return nil, err
		}

		if sch.ScheduleType == scheduledomain.TypeSpecificDates {
			idsForDates = append(idsForDates, sch.ID)
		}

		list = append(list, *sch)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(idsForDates) == 0 {
		return list, nil
	}

	m, err := r.loadDatesMap(ctx, idsForDates)
	if err != nil {
		return nil, err
	}

	for i := range list {
		if list[i].ScheduleType != scheduledomain.TypeSpecificDates {
			continue
		}

		list[i].SpecificDates = m[list[i].ID]
	}

	return list, nil
}

func (r *ScheduleRepository) GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	const q = `
		SELECT id, title, description, status, schedule_type, every_n_days, day_of_month,
			is_active, start_date, end_date, last_generated_at, created_at, updated_at
		FROM create_tasks_rules
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, q, id)
	sch, err := scanScheduleRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduledomain.ErrNotFound
		}

		return nil, err
	}

	if sch.ScheduleType == scheduledomain.TypeSpecificDates {
		dates, err := r.loadDatesForSchedule(ctx, r.pool, sch.ID)
		if err != nil {
			return nil, err
		}

		sch.SpecificDates = dates
	}

	return sch, nil
}

func (r *ScheduleRepository) SetLastGeneratedAt(ctx context.Context, id int64, at time.Time) error {
	const q = `
		UPDATE create_tasks_rules
		SET last_generated_at = $1, updated_at = $2
		WHERE id = $3
	`

	result, err := r.pool.Exec(ctx, q, at, at, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return scheduledomain.ErrNotFound
	}

	return nil
}

func insertScheduleDates(ctx context.Context, tx pgx.Tx, scheduleID int64, dates []time.Time) error {
	for _, d := range dates {
		dn := normalizeDate(d)
		_, err := tx.Exec(ctx,
			`INSERT INTO create_tasks_date (schedule_id, run_date) VALUES ($1, $2::date) ON CONFLICT (schedule_id, run_date) DO NOTHING`,
			scheduleID, dn,
		)
		if err != nil {
			return fmt.Errorf("insert schedule date: %w", err)
		}
	}

	return nil
}

func (r *ScheduleRepository) loadDatesForSchedule(ctx context.Context, pool queryer, scheduleID int64) ([]time.Time, error) {
	const q = `
		SELECT run_date
		FROM create_tasks_date
		WHERE schedule_id = $1
		ORDER BY run_date
	`

	rows, err := pool.Query(ctx, q, scheduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]time.Time, 0)
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}

		out = append(out, normalizeDate(d))
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func (r *ScheduleRepository) loadDatesMap(ctx context.Context, ids []int64) (map[int64][]time.Time, error) {
	const q = `
		SELECT schedule_id, run_date
		FROM create_tasks_date
		WHERE schedule_id = ANY($1::bigint[])
		ORDER BY schedule_id, run_date
	`

	rows, err := r.pool.Query(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := make(map[int64][]time.Time)
	for rows.Next() {
		var sid int64
		var d time.Time
		if err := rows.Scan(&sid, &d); err != nil {
			return nil, err
		}

		m[sid] = append(m[sid], normalizeDate(d))
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return m, nil
}

type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func scanScheduleRow(row interface {
	Scan(dest ...any) error
}) (*scheduledomain.Schedule, error) {
	var s scheduledomain.Schedule
	var st string
	var everyN sql.NullInt64
	var dom sql.NullInt64
	var endDate sql.NullTime
	var lastGen sql.NullTime

	if err := row.Scan(
		&s.ID,
		&s.Title,
		&s.Description,
		&s.Status,
		&st,
		&everyN,
		&dom,
		&s.IsActive,
		&s.StartDate,
		&endDate,
		&lastGen,
		&s.CreatedAt,
		&s.UpdatedAt,
	); err != nil {
		return nil, err
	}

	s.StartDate = normalizeDate(s.StartDate)
	s.ScheduleType = scheduledomain.Type(st)
	if everyN.Valid {
		v := int(everyN.Int64)
		s.EveryNDays = &v
	}

	if dom.Valid {
		v := int(dom.Int64)
		s.DayOfMonth = &v
	}

	if endDate.Valid {
		t := normalizeDate(endDate.Time)
		s.EndDate = &t
	} else {
		s.EndDate = nil
	}

	if lastGen.Valid {
		t := lastGen.Time
		s.LastGeneratedAt = &t
	}

	return &s, nil
}

func scanScheduleRows(rows pgx.Rows) (*scheduledomain.Schedule, error) {
	var s scheduledomain.Schedule
	var st string
	var everyN sql.NullInt64
	var dom sql.NullInt64
	var endDate sql.NullTime
	var lastGen sql.NullTime

	if err := rows.Scan(
		&s.ID,
		&s.Title,
		&s.Description,
		&s.Status,
		&st,
		&everyN,
		&dom,
		&s.IsActive,
		&s.StartDate,
		&endDate,
		&lastGen,
		&s.CreatedAt,
		&s.UpdatedAt,
	); err != nil {
		return nil, err
	}

	s.StartDate = normalizeDate(s.StartDate)
	s.ScheduleType = scheduledomain.Type(st)
	if everyN.Valid {
		v := int(everyN.Int64)
		s.EveryNDays = &v
	}

	if dom.Valid {
		v := int(dom.Int64)
		s.DayOfMonth = &v
	}

	if endDate.Valid {
		t := normalizeDate(endDate.Time)
		s.EndDate = &t
	}

	if lastGen.Valid {
		t := lastGen.Time
		s.LastGeneratedAt = &t
	}

	return &s, nil
}

func nullInt(v *int) any {
	if v == nil {
		return nil
	}

	return *v
}

func nullSmallInt(v *int) any {
	if v == nil {
		return nil
	}

	return *v
}

func nullTimePtr(v *time.Time) any {
	if v == nil {
		return nil
	}

	return *v
}

func normalizeDate(t time.Time) time.Time {
	y, m, d := t.In(time.UTC).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
