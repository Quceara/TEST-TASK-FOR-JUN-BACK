package handlers

import (
	"errors"
	"net/http"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
	scheduleusecase "example.com/taskservice/internal/usecase/schedule"
)

const dateLayout = "2006-01-02"

type ScheduleHandler struct {
	usecase scheduleusecase.Usecase
}

func NewScheduleHandler(usecase scheduleusecase.Usecase) *ScheduleHandler {
	return &ScheduleHandler{usecase: usecase}
}

type scheduleWriteDTO struct {
	Title         string            `json:"title"`
	Description   string            `json:"description"`
	Status        taskdomain.Status `json:"status"`
	ScheduleType  string            `json:"schedule_type"`
	EveryNDays    *int              `json:"every_n_days,omitempty"`
	DayOfMonth    *int              `json:"day_of_month,omitempty"`
	IsActive      bool              `json:"is_active"`
	StartDate     string            `json:"start_date"`
	EndDate       *string           `json:"end_date,omitempty"`
	SpecificDates []string          `json:"specific_dates,omitempty"`
}

type scheduleResponseDTO struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Status          string     `json:"status"`
	ScheduleType    string     `json:"schedule_type"`
	EveryNDays      *int       `json:"every_n_days,omitempty"`
	DayOfMonth      *int       `json:"day_of_month,omitempty"`
	IsActive        bool       `json:"is_active"`
	StartDate       string     `json:"start_date"`
	EndDate         *string    `json:"end_date,omitempty"`
	LastGeneratedAt *time.Time `json:"last_generated_at,omitempty"`
	SpecificDates   []string   `json:"specific_dates,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type generateTasksBody struct {
	Date string `json:"date"`
}

func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req scheduleWriteDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := scheduleWriteDTOToCreateInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.CreateSchedule(r.Context(), input)
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newScheduleDTO(created))
}

func (h *ScheduleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	sch, err := h.usecase.GetSchedule(r.Context(), id)
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newScheduleDTO(sch))
}

func (h *ScheduleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req scheduleWriteDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := scheduleWriteDTOToUpdateInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err := h.usecase.UpdateSchedule(r.Context(), id, input)
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newScheduleDTO(updated))
}

func (h *ScheduleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.DeleteSchedule(r.Context(), id); err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ScheduleHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.usecase.ListSchedules(r.Context())
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	out := make([]scheduleResponseDTO, 0, len(list))
	for i := range list {
		out = append(out, newScheduleDTO(&list[i]))
	}

	writeJSON(w, http.StatusOK, out)
}

func (h *ScheduleHandler) GenerateTasksForDate(w http.ResponseWriter, r *http.Request) {
	var body generateTasksBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if body.Date == "" {
		writeError(w, http.StatusBadRequest, errors.New("date is required"))
		return
	}

	d, err := time.ParseInLocation(dateLayout, body.Date, time.UTC)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("date must be YYYY-MM-DD"))
		return
	}

	tasks, err := h.usecase.GenerateTasksForDate(r.Context(), d)
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	response := make([]taskDTO, 0, len(tasks))
	for i := range tasks {
		response = append(response, newTaskDTO(&tasks[i]))
	}

	writeJSON(w, http.StatusCreated, response)
}

func scheduleWriteDTOToCreateInput(dto scheduleWriteDTO) (scheduleusecase.CreateScheduleInput, error) {
	st, err := parseScheduleType(dto.ScheduleType)
	if err != nil {
		return scheduleusecase.CreateScheduleInput{}, err
	}

	start, err := parseDateRequired(dto.StartDate)
	if err != nil {
		return scheduleusecase.CreateScheduleInput{}, err
	}

	var end *time.Time
	if dto.EndDate != nil && *dto.EndDate != "" {
		e, err := parseDateRequired(*dto.EndDate)
		if err != nil {
			return scheduleusecase.CreateScheduleInput{}, err
		}

		end = &e
	}

	specific, err := parseSpecificDates(dto.SpecificDates)
	if err != nil {
		return scheduleusecase.CreateScheduleInput{}, err
	}

	if dto.Status == "" {
		dto.Status = taskdomain.StatusNew
	}

	return scheduleusecase.CreateScheduleInput{
		Title:         dto.Title,
		Description:   dto.Description,
		Status:        dto.Status,
		ScheduleType:  st,
		EveryNDays:    dto.EveryNDays,
		DayOfMonth:    dto.DayOfMonth,
		IsActive:      dto.IsActive,
		StartDate:     start,
		EndDate:       end,
		SpecificDates: specific,
	}, nil
}

func scheduleWriteDTOToUpdateInput(dto scheduleWriteDTO) (scheduleusecase.UpdateScheduleInput, error) {
	st, err := parseScheduleType(dto.ScheduleType)
	if err != nil {
		return scheduleusecase.UpdateScheduleInput{}, err
	}

	start, err := parseDateRequired(dto.StartDate)
	if err != nil {
		return scheduleusecase.UpdateScheduleInput{}, err
	}

	var end *time.Time
	if dto.EndDate != nil && *dto.EndDate != "" {
		e, err := parseDateRequired(*dto.EndDate)
		if err != nil {
			return scheduleusecase.UpdateScheduleInput{}, err
		}

		end = &e
	}

	specific, err := parseSpecificDates(dto.SpecificDates)
	if err != nil {
		return scheduleusecase.UpdateScheduleInput{}, err
	}

	if dto.Status == "" {
		dto.Status = taskdomain.StatusNew
	}

	return scheduleusecase.UpdateScheduleInput{
		Title:         dto.Title,
		Description:   dto.Description,
		Status:        dto.Status,
		ScheduleType:  st,
		EveryNDays:    dto.EveryNDays,
		DayOfMonth:    dto.DayOfMonth,
		IsActive:      dto.IsActive,
		StartDate:     start,
		EndDate:       end,
		SpecificDates: specific,
	}, nil
}

func parseScheduleType(s string) (scheduledomain.Type, error) {
	t := scheduledomain.Type(s)
	if !t.Valid() {
		return "", errors.New("invalid schedule_type")
	}

	return t, nil
}

func parseDateRequired(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, errors.New("start_date is required")
	}

	t, err := time.ParseInLocation(dateLayout, s, time.UTC)
	if err != nil {
		return time.Time{}, errors.New("date must be YYYY-MM-DD")
	}

	return t, nil
}

func parseSpecificDates(dates []string) ([]time.Time, error) {
	if len(dates) == 0 {
		return nil, nil
	}

	out := make([]time.Time, 0, len(dates))
	for _, s := range dates {
		t, err := time.ParseInLocation(dateLayout, s, time.UTC)
		if err != nil {
			return nil, errors.New("specific_dates must be YYYY-MM-DD")
		}

		out = append(out, t)
	}

	return out, nil
}

func newScheduleDTO(s *scheduledomain.Schedule) scheduleResponseDTO {
	dto := scheduleResponseDTO{
		ID:              s.ID,
		Title:           s.Title,
		Description:     s.Description,
		Status:          s.Status,
		ScheduleType:    string(s.ScheduleType),
		EveryNDays:      s.EveryNDays,
		DayOfMonth:      s.DayOfMonth,
		IsActive:        s.IsActive,
		StartDate:       s.StartDate.UTC().Format(dateLayout),
		LastGeneratedAt: s.LastGeneratedAt,
		CreatedAt:       s.CreatedAt,
		UpdatedAt:       s.UpdatedAt,
	}

	if s.EndDate != nil {
		es := s.EndDate.UTC().Format(dateLayout)
		dto.EndDate = &es
	}

	if len(s.SpecificDates) > 0 {
		dto.SpecificDates = make([]string, 0, len(s.SpecificDates))
		for _, d := range s.SpecificDates {
			dto.SpecificDates = append(dto.SpecificDates, d.UTC().Format(dateLayout))
		}
	}

	return dto
}

func writeScheduleUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, scheduledomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, scheduleusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}
