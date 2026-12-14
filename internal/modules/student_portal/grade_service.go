package student_portal

import (
	"context"
	"fmt"
	"sort"
	"time"

	"backend-lingualoop/pkg/dbutil"
)

func (s *service) GetMyGrades(ctx context.Context, userID string) (*StudentGradesResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	return s.buildGradesForContext(ctx, studentID, classCtx)
}

func (s *service) buildGradesForContext(ctx context.Context, studentID string, classCtx *StudentClassContext) (*StudentGradesResponse, error) {
	subjects, err := s.repo.GetEnrolledSubjectClasses(
		ctx, studentID, classCtx.ClassID, classCtx.AcademicYearID, classCtx.HomeroomTeacher,
	)
	if err != nil {
		return nil, err
	}

	assessments, err := s.repo.GetStudentGradeAssessments(
		ctx, studentID, classCtx.ClassID, classCtx.AcademicYearID, classCtx.Semester,
	)
	if err != nil {
		return nil, err
	}

	summaryList := buildSubjectGradeSummaries(subjects, assessments, classCtx.PassingGrade, s.loc)

	var sumAvg, sumTugas, sumUTS float64
	var utsCount, passedCount int
	for _, sub := range summaryList {
		sumAvg += sub.AverageScore
		sumTugas += sub.TugasAvg
		if sub.UTSScore != nil {
			sumUTS += *sub.UTSScore
			utsCount++
		}
		if sub.IsAboveKKM {
			passedCount++
		}
	}

	overallAvg := 0.0
	tugasOverall := 0.0
	if len(summaryList) > 0 {
		overallAvg = dbutil.Round1(sumAvg / float64(len(summaryList)))
		tugasOverall = dbutil.Round1(sumTugas / float64(len(summaryList)))
	}
	utsOverall := 0.0
	if utsCount > 0 {
		utsOverall = dbutil.Round1(sumUTS / float64(utsCount))
	}

	return &StudentGradesResponse{
		AcademicYear:   classCtx.AcademicYear,
		Semester:       formatSemesterLabel(classCtx.Semester),
		KKM:            classCtx.PassingGrade,
		OverallAverage: overallAvg,
		Predicate:      gradePredicate(overallAvg),
		PassedCount:    passedCount,
		TugasOverall:   tugasOverall,
		UTSOverall:     utsOverall,
		Subjects:       summaryList,
	}, nil
}

func (s *service) GetReportCard(ctx context.Context, userID string) (*StudentReportCardResponse, error) {
	studentID, err := s.repo.GetStudentIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	classCtx, err := s.repo.GetActiveClassContext(ctx, studentID)
	if err != nil {
		return nil, err
	}

	grades, err := s.buildGradesForContext(ctx, studentID, classCtx)
	if err != nil {
		return nil, err
	}

	attSummary, err := s.repo.GetStudentAttendanceSummary(ctx, studentID, classCtx.ClassID)
	if err != nil {
		return nil, err
	}

	homeroomNote, err := s.repo.GetLatestHomeroomNote(ctx, studentID, classCtx.ClassID)
	if err != nil {
		return nil, err
	}

	reportSubjects := make([]ReportCardSubjectDTO, 0, len(grades.Subjects))
	for _, sub := range grades.Subjects {
		desc := "Belum memenuhi capaian minimum KKM, perlu bimbingan lanjutan."
		if sub.IsAboveKKM {
			desc = fmt.Sprintf("Tuntas melampaui KKM dengan predikat %s.", sub.Predicate)
		}
		reportSubjects = append(reportSubjects, ReportCardSubjectDTO{
			SubjectCode: sub.SubjectCode,
			SubjectName: sub.SubjectName,
			KKM:         sub.KKM,
			FinalScore:  sub.AverageScore,
			Predicate:   sub.Predicate,
			IsPassing:   sub.IsAboveKKM,
			Description: desc,
		})
	}

	return &StudentReportCardResponse{
		StudentName:     classCtx.StudentName,
		NIS:             classCtx.NIS,
		ClassName:       classCtx.ClassName,
		MajorName:       classCtx.MajorName,
		AcademicYear:    classCtx.AcademicYear,
		Semester:        formatSemesterLabel(classCtx.Semester),
		HomeroomTeacher: classCtx.HomeroomTeacher,
		HomeroomNote:    homeroomNote,
		OverallAverage:  grades.OverallAverage,
		OverallGrade:    grades.Predicate,
		Attendance:      attSummary,
		Subjects:        reportSubjects,
	}, nil
}

func buildSubjectGradeSummaries(
	subjects []StudentSubjectClassDTO,
	rows []GradeAssessmentRow,
	kkm int,
	loc *time.Location,
) []SubjectGradeSummaryDTO {
	bySubject := make(map[string][]GradeAssessmentRow)
	for _, r := range rows {
		bySubject[r.SubjectID] = append(bySubject[r.SubjectID], r)
	}

	result := make([]SubjectGradeSummaryDTO, 0, len(subjects))
	for _, sub := range subjects {
		subRows := bySubject[sub.SubjectID]
		var tugasSum, kuisSum float64
		var tugasCount, kuisCount int
		var utsScore, uasScore *float64
		var totalSum float64
		var totalCount int

		items := make([]GradeAssessmentDTO, 0, len(subRows))
		for _, r := range subRows {
			if r.Score == nil {
				continue
			}
			val := dbutil.Round1(*r.Score)
			totalSum += val
			totalCount++

			switch r.Type {
			case "QUIZ":
				kuisSum += val
				kuisCount++
			case "UTS":
				v := val
				utsScore = &v
			case "UAS":
				v := val
				uasScore = &v
			default:
				tugasSum += val
				tugasCount++
			}

			dateText := "-"
			if r.GradedAt != nil {
				dateText = r.GradedAt.In(loc).Format("02 Jan 2006")
			} else if r.SubmissionDate != nil {
				dateText = r.SubmissionDate.In(loc).Format("02 Jan 2006")
			}

			items = append(items, GradeAssessmentDTO{
				ID:          r.AssignmentID,
				Title:       r.Title,
				Category:    r.Type,
				Date:        dateText,
				Score:       val,
				MaxScore:    r.MaxScore,
				TeacherNote: r.TeacherNote,
			})
		}

		tugasAvg := 0.0
		if tugasCount > 0 {
			tugasAvg = dbutil.Round1(tugasSum / float64(tugasCount))
		}
		kuisAvg := 0.0
		if kuisCount > 0 {
			kuisAvg = dbutil.Round1(kuisSum / float64(kuisCount))
		}
		avgScore := 0.0
		if totalCount > 0 {
			avgScore = dbutil.Round1(totalSum / float64(totalCount))
		}

		result = append(result, SubjectGradeSummaryDTO{
			SubjectID:    sub.SubjectID,
			SubjectCode:  sub.Code,
			SubjectName:  sub.SubjectName,
			TeacherName:  sub.TeacherName,
			KKM:          kkm,
			TugasAvg:     tugasAvg,
			KuisAvg:      kuisAvg,
			UTSScore:     utsScore,
			UASScore:     uasScore,
			AverageScore: avgScore,
			Predicate:    gradePredicate(avgScore),
			IsAboveKKM:   avgScore >= float64(kkm),
			Assessments:  items,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].SubjectName < result[j].SubjectName
	})
	return result
}

func gradePredicate(score float64) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 82:
		return "B+"
	case score >= 75:
		return "B"
	case score >= 68:
		return "C+"
	case score >= 60:
		return "C"
	default:
		return "D"
	}
}
