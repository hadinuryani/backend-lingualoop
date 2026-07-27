package schedule

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// Mock Repository

type mockRepository struct {
	config       *ScheduleConfig
	configErr    error
	saveConfErr  error
	schedules    []*Schedule
	schedule     *Schedule
	findErr      error
	findByIDErr  error
	classClash   bool
	classErr     error
	teacherClash bool
	teacherErr   error
	createErr    error
	updateErr    error
	deleteErr    error
}

func (m *mockRepository) GetConfig(ctx context.Context) (*ScheduleConfig, error) {
	if m.configErr != nil {
		return nil, m.configErr
	}
	return m.config, nil
}
func (m *mockRepository) SaveConfig(ctx context.Context, config *ScheduleConfig) error {
	return m.saveConfErr
}
func (m *mockRepository) FindAll(ctx context.Context) ([]*Schedule, error) {
	return m.schedules, m.findErr
}
func (m *mockRepository) FindByClass(ctx context.Context, classID, academicYearID string) ([]*Schedule, error) {
	return m.schedules, m.findErr
}
func (m *mockRepository) FindByID(ctx context.Context, id string) (*Schedule, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	if m.schedule != nil && m.schedule.ID == id {
		return m.schedule, nil
	}
	return nil, ErrScheduleNotFound
}
func (m *mockRepository) FindClassClash(ctx context.Context, classID, academicYearID, day string, period int, exceptID string) (bool, error) {
	return m.classClash, m.classErr
}
func (m *mockRepository) FindTeacherClash(ctx context.Context, teacherID, academicYearID, day string, period int, exceptID string) (bool, error) {
	return m.teacherClash, m.teacherErr
}
func (m *mockRepository) Create(ctx context.Context, s *Schedule) error {
	return m.createErr
}
func (m *mockRepository) Update(ctx context.Context, s *Schedule) error {
	return m.updateErr
}
func (m *mockRepository) Delete(ctx context.Context, id string) error {
	return m.deleteErr
}
func (m *mockRepository) DeleteByClass(ctx context.Context, classID, academicYearID string) error {
	return m.deleteErr
}

// Helper

func sampleSchedule() *Schedule {
	now := time.Now()
	return &Schedule{
		ID:             "sch-1",
		AcademicYearID: "ay-1",
		ClassID:        "class-1",
		SubjectID:      "sub-1",
		TeacherID:      "t-1",
		Day:            "Senin",
		Period:         1,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// Tests

func TestGetConfig_FallbackDefaultsOnNoRows(t *testing.T) {
	svc := NewService(&mockRepository{configErr: sql.ErrNoRows})

	res, err := svc.GetConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.PeriodsPerDay != 10 || res.PeriodDuration != 45 || res.StartTime != "07:00" {
		t.Errorf("unexpected default config: %+v", res)
	}
}

func TestSaveConfig_Success(t *testing.T) {
	svc := NewService(&mockRepository{})

	req := ScheduleConfigRequest{
		PeriodsPerDay:     8,
		PeriodDuration:    45,
		StartTime:         "07:30",
		BreakAfterPeriods: []int{4},
		BreakDurations:    []int{15},
		ActiveDays:        []string{"Senin", "Selasa"},
	}

	res, err := svc.SaveConfig(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.PeriodsPerDay != 8 || res.StartTime != "07:30" {
		t.Errorf("unexpected response: %+v", res)
	}
}

func TestCreate_InvalidInput(t *testing.T) {
	svc := NewService(&mockRepository{})

	t.Run("period <= 0", func(t *testing.T) {
		_, err := svc.Create(context.Background(), ScheduleRequest{
			Day:    "Senin",
			Period: 0,
		})
		if err == nil {
			t.Error("expected error for period=0")
		}
	})

	t.Run("empty day", func(t *testing.T) {
		_, err := svc.Create(context.Background(), ScheduleRequest{
			Day:    "",
			Period: 1,
		})
		if err == nil {
			t.Error("expected error for empty day")
		}
	})
}

func TestCreate_ClassClash(t *testing.T) {
	svc := NewService(&mockRepository{
		classClash: true,
	})

	req := ScheduleRequest{
		AcademicYearID: "ay-1",
		ClassID:        "class-1",
		TeacherID:      "t-1",
		Day:            "Senin",
		Period:         1,
	}

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrClassClash) {
		t.Errorf("expected ErrClassClash, got %v", err)
	}
}

func TestCreate_TeacherClash(t *testing.T) {
	svc := NewService(&mockRepository{
		classClash:   false,
		teacherClash: true,
	})

	req := ScheduleRequest{
		AcademicYearID: "ay-1",
		ClassID:        "class-1",
		TeacherID:      "t-1",
		Day:            "Senin",
		Period:         1,
	}

	_, err := svc.Create(context.Background(), req)
	if !errors.Is(err, ErrTeacherClash) {
		t.Errorf("expected ErrTeacherClash, got %v", err)
	}
}

func TestCreate_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		classClash:   false,
		teacherClash: false,
	})

	req := ScheduleRequest{
		AcademicYearID: "ay-1",
		ClassID:        "class-1",
		TeacherID:      "t-1",
		Day:            "Senin",
		Period:         1,
	}

	res, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Day != "Senin" || res.Period != 1 {
		t.Errorf("unexpected response: %+v", res)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{findByIDErr: ErrScheduleNotFound})

	_, err := svc.Update(context.Background(), "nonexistent", ScheduleRequest{Day: "Senin", Period: 1})
	if !errors.Is(err, ErrScheduleNotFound) {
		t.Errorf("expected ErrScheduleNotFound, got %v", err)
	}
}

func TestDelete_Success(t *testing.T) {
	svc := NewService(&mockRepository{})

	err := svc.Delete(context.Background(), "sch-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
