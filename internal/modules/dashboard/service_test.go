package dashboard

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Mock Repository

type mockRepository struct {
	teachers      int
	teachersErr   error
	students      int
	studentsErr   error
	classes       int
	classesErr    error
	majors        int
	majorsErr     error
	genders       []GenderStat
	gendersErr    error
	levels        []LevelStat
	levelsErr     error
	registrations []RecentRegistration
	regsErr       error
}

func (m *mockRepository) GetTotalTeachers(ctx context.Context) (int, error) {
	return m.teachers, m.teachersErr
}
func (m *mockRepository) GetTotalStudents(ctx context.Context) (int, error) {
	return m.students, m.studentsErr
}
func (m *mockRepository) GetTotalClasses(ctx context.Context) (int, error) {
	return m.classes, m.classesErr
}
func (m *mockRepository) GetTotalMajors(ctx context.Context) (int, error) {
	return m.majors, m.majorsErr
}
func (m *mockRepository) GetGenderDemographics(ctx context.Context) ([]GenderStat, error) {
	return m.genders, m.gendersErr
}
func (m *mockRepository) GetClassLevelDistribution(ctx context.Context) ([]LevelStat, error) {
	return m.levels, m.levelsErr
}
func (m *mockRepository) GetRecentRegistrations(ctx context.Context) ([]RecentRegistration, error) {
	return m.registrations, m.regsErr
}

// Tests

func TestGetDashboardData_Success(t *testing.T) {
	now := time.Date(2026, 7, 26, 14, 30, 0, 0, time.UTC)
	repo := &mockRepository{
		teachers: 15,
		students: 350,
		classes:  12,
		majors:   3,
		genders:  []GenderStat{{Gender: "L", Count: 180}, {Gender: "P", Count: 170}},
		levels:   []LevelStat{{Level: "X", Count: 4}, {Level: "XI", Count: 4}, {Level: "XII", Count: 4}},
		registrations: []RecentRegistration{
			{ID: "reg-1", FullName: "Budi", Role: "Student", CreatedAt: now},
			{ID: "reg-2", FullName: "Siti", Role: "Teacher", CreatedAt: now},
		},
	}

	svc := NewService(repo)
	res, err := svc.GetDashboardData(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(res.Stats) != 4 {
		t.Errorf("expected 4 stat cards, got %d", len(res.Stats))
	}
	if res.Stats[0].Value != "15" || res.Stats[1].Value != "350" {
		t.Errorf("unexpected stat card values: %v, %v", res.Stats[0].Value, res.Stats[1].Value)
	}
	if len(res.RecentActivities) != 2 {
		t.Errorf("expected 2 recent activities, got %d", len(res.RecentActivities))
	}
	if res.RecentActivities[0].Action != "Pendaftaran Siswa Baru" {
		t.Errorf("expected Student registration action, got %q", res.RecentActivities[0].Action)
	}
	if res.RecentActivities[1].Action != "Pendaftaran Guru Baru" {
		t.Errorf("expected Teacher registration action, got %q", res.RecentActivities[1].Action)
	}
	if len(res.Shortcuts) != 4 {
		t.Errorf("expected 4 static shortcuts, got %d", len(res.Shortcuts))
	}
}

func TestGetDashboardData_PartialErrorsHandledGracefully(t *testing.T) {
	repo := &mockRepository{
		teachersErr: errors.New("db error"),
		gendersErr:  errors.New("db error"),
		regsErr:     errors.New("db error"),
	}

	svc := NewService(repo)
	res, err := svc.GetDashboardData(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.RecentActivities == nil {
		t.Error("expected non-nil empty slice for RecentActivities when query fails")
	}
}
