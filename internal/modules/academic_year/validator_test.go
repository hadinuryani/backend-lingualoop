package academic_year

import (
	"database/sql"
	"errors"
	"testing"
	"time"
)

// Tests: Date parsing and formatting helpers

func TestParseDate(t *testing.T) {
	t.Run("valid date", func(t *testing.T) {
		res, err := parseDate("2026-07-01")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Year() != 2026 || res.Month() != 7 || res.Day() != 1 {
			t.Errorf("expected 2026-07-01, got %s", res.Format("2006-01-02"))
		}
	})

	t.Run("empty string", func(t *testing.T) {
		_, err := parseDate("")
		if err == nil {
			t.Error("expected error for empty string")
		}
	})

	t.Run("invalid format", func(t *testing.T) {
		_, err := parseDate("01-07-2026")
		if err == nil {
			t.Error("expected error for wrong format")
		}
	})
}

func TestParseNullDate(t *testing.T) {
	t.Run("empty string returns invalid nulltime", func(t *testing.T) {
		nt, err := parseNullDate("")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if nt.Valid {
			t.Error("expected Valid=false")
		}
	})

	t.Run("valid string returns valid nulltime", func(t *testing.T) {
		nt, err := parseNullDate("2026-07-01")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !nt.Valid {
			t.Fatal("expected Valid=true")
		}
		if nt.Time.Format("2006-01-02") != "2026-07-01" {
			t.Errorf("expected 2026-07-01, got %s", nt.Time.Format("2006-01-02"))
		}
	})

	t.Run("invalid format returns ErrInvalidDateFormat", func(t *testing.T) {
		_, err := parseNullDate("invalid-date")
		if !errors.Is(err, ErrInvalidDateFormat) {
			t.Errorf("expected ErrInvalidDateFormat, got %v", err)
		}
	})
}

func TestFormatDate(t *testing.T) {
	if formatDate(time.Time{}) != "" {
		t.Error("expected empty string for zero time")
	}
	sample := time.Date(2026, 7, 26, 0, 0, 0, 0, time.UTC)
	if formatDate(sample) != "2026-07-26" {
		t.Errorf("expected '2026-07-26', got %q", formatDate(sample))
	}
}

func TestFormatNullDate(t *testing.T) {
	if formatNullDate(sql.NullTime{Valid: false}) != "" {
		t.Error("expected empty string for invalid nulltime")
	}
	sample := time.Date(2026, 7, 26, 0, 0, 0, 0, time.UTC)
	nt := sql.NullTime{Time: sample, Valid: true}
	if formatNullDate(nt) != "2026-07-26" {
		t.Errorf("expected '2026-07-26', got %q", formatNullDate(nt))
	}
}

// Tests: validateAndParseRequest

func validAcademicYearRequest() AcademicYearRequest {
	return AcademicYearRequest{
		Year:                     "2026/2027",
		StartDate:                "2026-07-15",
		EndDate:                  "2027-06-30",
		SemesterGanjilStart:      "2026-07-15",
		SemesterGanjilKbm:        "2026-11-30",
		SemesterGanjilAssessment: "2026-12-15",
		SemesterGenapStart:       "2027-01-05",
		SemesterGenapKbm:         "2027-05-30",
		SemesterGenapAssessment:  "2027-06-15",
	}
}

func TestValidateAndParseRequest_Success(t *testing.T) {
	req := validAcademicYearRequest()
	dates, err := validateAndParseRequest(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if dates.StartDate.Format("2006-01-02") != "2026-07-15" {
		t.Errorf("expected StartDate=2026-07-15, got %s", dates.StartDate.Format("2006-01-02"))
	}
	if dates.EndDate.Format("2006-01-02") != "2027-06-30" {
		t.Errorf("expected EndDate=2027-06-30, got %s", dates.EndDate.Format("2006-01-02"))
	}
	if !dates.Ganjil.Start.Valid || dates.Ganjil.Start.Time.Format("2006-01-02") != "2026-07-15" {
		t.Errorf("expected Ganjil Start=2026-07-15")
	}
	if !dates.Genap.Start.Valid || dates.Genap.Start.Time.Format("2006-01-02") != "2027-01-05" {
		t.Errorf("expected Genap Start=2027-01-05")
	}
}

func TestValidateAndParseRequest_InvalidYearFormat(t *testing.T) {
	invalidYears := []string{"2026-2027", "2026", "2026/27", "2026/2027/2028", "abc/def"}

	for _, yr := range invalidYears {
		t.Run(yr, func(t *testing.T) {
			req := validAcademicYearRequest()
			req.Year = yr
			_, err := validateAndParseRequest(req)
			if !errors.Is(err, ErrInvalidYearFormat) {
				t.Errorf("expected ErrInvalidYearFormat for year %q, got %v", yr, err)
			}
		})
	}
}

func TestValidateAndParseRequest_InvalidYearSequence(t *testing.T) {
	invalidSequences := []string{"2026/2026", "2026/2028", "2026/2025"}

	for _, yr := range invalidSequences {
		t.Run(yr, func(t *testing.T) {
			req := validAcademicYearRequest()
			req.Year = yr
			_, err := validateAndParseRequest(req)
			if !errors.Is(err, ErrInvalidYearSequence) {
				t.Errorf("expected ErrInvalidYearSequence for year %q, got %v", yr, err)
			}
		})
	}
}

func TestValidateAndParseRequest_EndDateBeforeStartDate(t *testing.T) {
	req := validAcademicYearRequest()
	req.StartDate = "2027-06-30"
	req.EndDate = "2026-07-15"

	_, err := validateAndParseRequest(req)
	if !errors.Is(err, ErrInvalidDate) {
		t.Errorf("expected ErrInvalidDate, got %v", err)
	}
}

func TestValidateAndParseRequest_YearMismatches(t *testing.T) {
	t.Run("startDate year mismatch", func(t *testing.T) {
		req := validAcademicYearRequest()
		req.StartDate = "2025-07-15" // year 2025 vs 2026

		_, err := validateAndParseRequest(req)
		if !errors.Is(err, ErrStartDateYearMismatch) {
			t.Errorf("expected ErrStartDateYearMismatch, got %v", err)
		}
	})

	t.Run("endDate year mismatch", func(t *testing.T) {
		req := validAcademicYearRequest()
		req.EndDate = "2028-06-30" // year 2028 vs 2027

		_, err := validateAndParseRequest(req)
		if !errors.Is(err, ErrEndDateYearMismatch) {
			t.Errorf("expected ErrEndDateYearMismatch, got %v", err)
		}
	})
}

func TestValidateAndParseRequest_OddBeforeEven(t *testing.T) {
	req := validAcademicYearRequest()
	// Both internal semester orders are valid, but Genap Start is before Ganjil Start
	req.SemesterGanjilStart = "2026-10-01"
	req.SemesterGanjilKbm = "2026-11-30"
	req.SemesterGanjilAssessment = "2026-12-15"

	req.SemesterGenapStart = "2026-08-01"
	req.SemesterGenapKbm = "2026-08-15"
	req.SemesterGenapAssessment = "2026-08-30"

	_, err := validateAndParseRequest(req)
	if !errors.Is(err, ErrOddBeforeEven) {
		t.Errorf("expected ErrOddBeforeEven, got %v", err)
	}
}

func TestValidateSemesterOrder(t *testing.T) {
	start := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	endKBM := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	assessment := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

	t.Run("valid order", func(t *testing.T) {
		sem := parsedSemester{
			Start:      sql.NullTime{Time: start, Valid: true},
			EndKBM:     sql.NullTime{Time: endKBM, Valid: true},
			Assessment: sql.NullTime{Time: assessment, Valid: true},
		}
		if err := validateSemesterOrder(sem); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("endKBM before start", func(t *testing.T) {
		sem := parsedSemester{
			Start:      sql.NullTime{Time: endKBM, Valid: true},
			EndKBM:     sql.NullTime{Time: start, Valid: true},
			Assessment: sql.NullTime{Time: assessment, Valid: true},
		}
		if err := validateSemesterOrder(sem); !errors.Is(err, ErrSemesterDateOrder) {
			t.Errorf("expected ErrSemesterDateOrder, got %v", err)
		}
	})

	t.Run("assessment before endKBM", func(t *testing.T) {
		sem := parsedSemester{
			Start:      sql.NullTime{Time: start, Valid: true},
			EndKBM:     sql.NullTime{Time: assessment, Valid: true},
			Assessment: sql.NullTime{Time: endKBM, Valid: true},
		}
		if err := validateSemesterOrder(sem); !errors.Is(err, ErrSemesterDateOrder) {
			t.Errorf("expected ErrSemesterDateOrder, got %v", err)
		}
	})
}
