package teacher_portal

import (
	"fmt"
	"sort"
	"strings"

	"backend-lingualoop/pkg/dbutil"
)

type homeroomClassMeta struct {
	ID            string
	AcademicYear  string
	Semester      string
	ClassName     string
	Major         string
	AYStatus      string
	TeacherName   string
	TotalStudents int
}

type homeroomStudentCore struct {
	ID     string
	NIS    string
	Name   string
	Gender string
	Avatar string
}

type homeroomAssignmentMeta struct {
	ID        string
	SubjectID string
	Title     string
	Type      string
	Deadline  string
}

type homeroomSubmissionRow struct {
	AssignmentID string
	StudentID    string
	Status       string
	Score        float64
	Time         string
	IsLate       bool
}

type homeroomFeedbackRow struct {
	ID          string
	StudentID   string
	StudentName string
	Date        string
	Category    string
	Notes       string
}

type homeroomRawData struct {
	ClassMetas      []homeroomClassMeta
	Selected        *homeroomClassMeta
	Students        []homeroomStudentCore
	SubjectTeachers []HomeroomSubjectTeacherDTO
	Assignments     []homeroomAssignmentMeta
	Submissions     []homeroomSubmissionRow
	Feedbacks       []homeroomFeedbackRow
}

func assembleHomeroomDashboard(raw *homeroomRawData) *HomeroomDashboardResponse {
	if raw == nil || raw.Selected == nil || len(raw.ClassMetas) == 0 {
		return &HomeroomDashboardResponse{
			HasHomeroom:     false,
			History:         []HomeroomHistoryDTO{},
			SubjectTeachers: []HomeroomSubjectTeacherDTO{},
			Students:        []HomeroomStudentDTO{},
			FeedbackLogs:    []HomeroomFeedbackDTO{},
		}
	}

	selected := raw.Selected
	history := buildHomeroomHistory(raw.ClassMetas)

	subjectTeachers := make([]HomeroomSubjectTeacherDTO, len(raw.SubjectTeachers))
	copy(subjectTeachers, raw.SubjectTeachers)
	subjectIndexByID := make(map[string]int, len(subjectTeachers))
	for i := range subjectTeachers {
		subjectTeachers[i].Assignments = []HomeroomAssignmentDTO{}
		subjectTeachers[i].StudentRosterMapel = []HomeroomRosterStudentDTO{}
		subjectIndexByID[subjectTeachers[i].SubjectID] = i
	}

	submMap := make(map[string]map[string]homeroomSubmissionRow)
	for _, row := range raw.Submissions {
		if submMap[row.AssignmentID] == nil {
			submMap[row.AssignmentID] = make(map[string]homeroomSubmissionRow)
		}
		submMap[row.AssignmentID][row.StudentID] = row
	}

	studentSubjectScores := make(map[string]map[string][]float64)
	studentSubjectTugasScores := make(map[string]map[string][]float64)
	studentSubjectUTSScores := make(map[string]map[string][]float64)
	studentSubjectUASScores := make(map[string]map[string][]float64)
	studentLateCount := make(map[string]int)
	studentMissingCount := make(map[string]int)
	totalLateAll := 0
	totalMissingAll := 0
	totalPossibleSubmissions := len(raw.Assignments) * len(raw.Students)
	totalCompletedSubmissions := 0

	for _, am := range raw.Assignments {
		subIdx, hasSubject := subjectIndexByID[am.SubjectID]
		submittedCount := 0
		lateCount := 0
		missingCount := 0
		subList := make([]HomeroomSubmissionDTO, 0, len(raw.Students))

		for _, sc := range raw.Students {
			entry, found := submMap[am.ID][sc.ID]
			if found && (entry.Status == "SUBMITTED" || entry.Status == "GRADED") {
				submittedCount++
				totalCompletedSubmissions++
				statusLabel := "Tepat Waktu"
				if entry.IsLate {
					statusLabel = "Terlambat"
					lateCount++
					studentLateCount[sc.ID]++
					totalLateAll++
				}
				subList = append(subList, HomeroomSubmissionDTO{
					Name:   sc.Name,
					Status: statusLabel,
					Time:   entry.Time,
					Score:  entry.Score,
				})
				if entry.Status == "GRADED" {
					appendSubjectGradeScore(studentSubjectScores, sc.ID, am.SubjectID, entry.Score)
					switch strings.ToUpper(am.Type) {
					case "UTS":
						appendSubjectGradeScore(studentSubjectUTSScores, sc.ID, am.SubjectID, entry.Score)
					case "UAS":
						appendSubjectGradeScore(studentSubjectUASScores, sc.ID, am.SubjectID, entry.Score)
					default:
						appendSubjectGradeScore(studentSubjectTugasScores, sc.ID, am.SubjectID, entry.Score)
					}
				}
			} else {
				missingCount++
				studentMissingCount[sc.ID]++
				totalMissingAll++
				subList = append(subList, HomeroomSubmissionDTO{
					Name:   sc.Name,
					Status: "Belum Mengumpulkan",
					Time:   "-",
					Score:  0,
				})
			}
		}

		if hasSubject {
			subjectTeachers[subIdx].Assignments = append(subjectTeachers[subIdx].Assignments, HomeroomAssignmentDTO{
				ID:                 am.ID,
				Title:              am.Title,
				ShortTitle:         am.Title,
				Deadline:           am.Deadline,
				TotalSubmitted:     submittedCount,
				LateCount:          lateCount,
				MissingCount:       missingCount,
				StudentSubmissions: subList,
			})
		}
	}

	students, classScoreSum, classScoreCount, studentsNeedAttention := evaluateHomeroomStudents(
		raw.Students, subjectTeachers, studentSubjectScores, studentLateCount, studentMissingCount,
	)

	populateSubjectTeacherRosters(
		raw.Students, subjectTeachers, studentSubjectScores, studentSubjectTugasScores, studentSubjectUTSScores, studentSubjectUASScores,
	)

	feedbackLogs := make([]HomeroomFeedbackDTO, 0, len(raw.Feedbacks))
	recentNoteByStudent := make(map[string]string)
	for _, row := range raw.Feedbacks {
		feedbackLogs = append(feedbackLogs, HomeroomFeedbackDTO{
			ID:            row.ID,
			StudentID:     row.StudentID,
			StudentName:   row.StudentName,
			Date:          row.Date,
			Category:      row.Category,
			Priority:      "Normal",
			HomeroomNotes: row.Notes,
			Status:        "Tersimpan",
		})
		if _, exists := recentNoteByStudent[row.StudentID]; !exists {
			recentNoteByStudent[row.StudentID] = row.Notes
		}
	}
	for i := range students {
		if note, ok := recentNoteByStudent[students[i].ID]; ok {
			students[i].RecentNote = note
		}
	}

	classAverage := 0.0
	if classScoreCount > 0 {
		classAverage = dbutil.Round1(classScoreSum / float64(classScoreCount))
	}
	completionRate := 0.0
	if totalPossibleSubmissions > 0 {
		completionRate = dbutil.Round1(float64(totalCompletedSubmissions) * 100 / float64(totalPossibleSubmissions))
	}

	for i := range history {
		if history[i].ID == selected.ID {
			history[i].ClassAverage = classAverage
			break
		}
	}

	return &HomeroomDashboardResponse{
		HasHomeroom: true,
		RombelInfo: &HomeroomRombelInfoDTO{
			ID:                       selected.ID,
			ClassName:                selected.ClassName,
			Major:                    selected.Major,
			HomeroomTeacher:          selected.TeacherName,
			AcademicYear:             fmt.Sprintf("%s - Semester %s", selected.AcademicYear, selected.Semester),
			TotalStudents:            len(students),
			ClassAverage:             classAverage,
			AssignmentCompletionRate: completionRate,
			TotalLateAssignments:     totalLateAll,
			TotalMissingAssignments:  totalMissingAll,
			StudentsNeedAttention:    studentsNeedAttention,
		},
		History:         history,
		SubjectTeachers: subjectTeachers,
		Students:        students,
		FeedbackLogs:    feedbackLogs,
	}
}

func appendSubjectGradeScore(target map[string]map[string][]float64, studentID, subjectID string, score float64) {
	if target[studentID] == nil {
		target[studentID] = make(map[string][]float64)
	}
	target[studentID][subjectID] = append(target[studentID][subjectID], score)
}

func averageScoreSlice(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	return dbutil.Round1(sum / float64(len(vals)))
}

func buildHomeroomHistory(metas []homeroomClassMeta) []HomeroomHistoryDTO {
	history := make([]HomeroomHistoryDTO, 0, len(metas))
	for _, m := range metas {
		st := "Selesai"
		notes := "Riwayat wali kelas pada tahun ajaran sebelumnya."
		if m.AYStatus == "Aktif" {
			st = "Aktif"
			notes = "Tahun ajaran berjalan. Wali kelas aktif saat ini."
		}
		history = append(history, HomeroomHistoryDTO{
			ID:            m.ID,
			AcademicYear:  m.AcademicYear,
			Semester:      m.Semester,
			ClassName:     m.ClassName,
			Major:         m.Major,
			TotalStudents: m.TotalStudents,
			ClassAverage:  0,
			PassRate:      100,
			Status:        st,
			Notes:         notes,
			Achievements:  []string{},
		})
	}
	return history
}

func evaluateHomeroomStudents(
	studentsCore []homeroomStudentCore,
	subjectTeachers []HomeroomSubjectTeacherDTO,
	studentSubjectScores map[string]map[string][]float64,
	studentLateCount map[string]int,
	studentMissingCount map[string]int,
) ([]HomeroomStudentDTO, float64, int, int) {
	students := make([]HomeroomStudentDTO, 0, len(studentsCore))
	classScoreSum := 0.0
	classScoreCount := 0
	studentsNeedAttention := 0

	for _, sc := range studentsCore {
		gradesBySubjectName := make(map[string]float64)
		var allAvgs []float64

		for _, st := range subjectTeachers {
			scores := studentSubjectScores[sc.ID][st.SubjectID]
			if len(scores) > 0 {
				avg := averageScoreSlice(scores)
				gradesBySubjectName[st.SubjectName] = avg
				allAvgs = append(allAvgs, avg)
			} else {
				gradesBySubjectName[st.SubjectName] = 0
			}
		}

		overallAvg := 0.0
		if len(allAvgs) > 0 {
			overallAvg = averageScoreSlice(allAvgs)
			classScoreSum += overallAvg
			classScoreCount++
		}

		late := studentLateCount[sc.ID]
		missing := studentMissingCount[sc.ID]
		status := "Baik"
		if (len(allAvgs) > 0 && overallAvg < 65) || missing >= 3 {
			status = "Risiko Kritis"
			studentsNeedAttention++
		} else if (len(allAvgs) > 0 && overallAvg < 75) || missing > 0 || late >= 3 {
			status = "Perlu Perhatian"
			studentsNeedAttention++
		}

		students = append(students, HomeroomStudentDTO{
			ID:             sc.ID,
			NISN:           sc.NIS,
			Name:           sc.Name,
			Gender:         sc.Gender,
			Avatar:         sc.Avatar,
			OverallAverage: overallAvg,
			Status:         status,
			MissingCount:   missing,
			LateCount:      late,
			Grades:         gradesBySubjectName,
			RecentNote:     "",
		})
	}

	rankedIdx := make([]int, len(students))
	for i := range students {
		rankedIdx[i] = i
	}
	sort.Slice(rankedIdx, func(i, j int) bool {
		return students[rankedIdx[i]].OverallAverage > students[rankedIdx[j]].OverallAverage
	})
	for rPos, idx := range rankedIdx {
		students[idx].Rank = rPos + 1
	}

	return students, classScoreSum, classScoreCount, studentsNeedAttention
}

func populateSubjectTeacherRosters(
	studentsCore []homeroomStudentCore,
	subjectTeachers []HomeroomSubjectTeacherDTO,
	studentSubjectScores, tugasScores, utsScores, uasScores map[string]map[string][]float64,
) {
	for i := range subjectTeachers {
		st := &subjectTeachers[i]
		st.TotalAssignments = len(st.Assignments)
		var sumAvg float64
		var cntAvg int
		for _, sc := range studentsCore {
			scores := studentSubjectScores[sc.ID][st.SubjectID]
			avg := averageScoreSlice(scores)
			if len(scores) > 0 {
				sumAvg += avg
				cntAvg++
			}
			statusText := "Aman"
			if len(scores) > 0 && avg < 75 {
				statusText = "Perlu Perhatian"
			}
			st.StudentRosterMapel = append(st.StudentRosterMapel, HomeroomRosterStudentDTO{
				Name:       sc.Name,
				NISN:       sc.NIS,
				Tugas:      averageScoreSlice(tugasScores[sc.ID][st.SubjectID]),
				UTS:        averageScoreSlice(utsScores[sc.ID][st.SubjectID]),
				UAS:        averageScoreSlice(uasScores[sc.ID][st.SubjectID]),
				Avg:        avg,
				StatusText: statusText,
			})
		}
		if cntAvg > 0 {
			st.AverageGrade = dbutil.Round1(sumAvg / float64(cntAvg))
		}
		if st.TotalAssignments > 0 && len(studentsCore) > 0 {
			subTotal := 0
			for _, a := range st.Assignments {
				subTotal += a.TotalSubmitted
			}
			st.CompletionRate = dbutil.Round1(float64(subTotal) * 100 / float64(st.TotalAssignments*len(studentsCore)))
		}
	}
}
