package academic_year

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"backend-lingualoop/internal/modules/class"
	"backend-lingualoop/internal/modules/student"
	"github.com/google/uuid"
)

type promotionLookups struct {
	getLevelCached     func(grade int) (string, string, bool)
	getMajorCodeCached func(majorID string) string
}

func (s *service) FinalizePromotion(ctx context.Context, id string, req FinalizePromotionRequest) (retErr error) {
	sourceYear, targetYear, newJob, err := s.preparePromotionJob(ctx, id, req)
	if err != nil {
		return err
	}

	var finalErr error
	defer func() {
		if r := recover(); r != nil {
			finalErr = fmt.Errorf("promotion panic: %v", r)
			retErr = ErrSystemFail
			slog.Error("Panic during FinalizePromotion", "panic", r)
		}
		finishedAt := time.Now()
		if finalErr != nil {
			newJob.Status = JobStatusFailed
		} else {
			newJob.Status = JobStatusDone
		}
		newJob.FinishedAt = &finishedAt
		newJob.UpdatedAt = finishedAt
		updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.repo.UpdatePromotionJob(updateCtx, newJob); err != nil {
			slog.Error("Failed to update promotion job status", "job_id", newJob.ID, "error", err)
		}
	}()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		finalErr = err
		return ErrSystemFail
	}
	defer tx.Rollback()

	sourceClasses, err := s.classRepo.FindAllByAcademicYear(ctx, sourceYear.ID)
	if err != nil {
		finalErr = err
		return err
	}
	sourceStudents, err := s.studentRepo.FindAllByAcademicYear(ctx, sourceYear.ID)
	if err != nil {
		finalErr = err
		return err
	}

	lookups := s.newPromotionLookups(ctx)
	now := time.Now()
	targetClasses, newClassMap := cloneClassesForPromotion(sourceClasses, targetYear.ID, now, lookups)
	if err := s.classRepo.CreateBatchTx(ctx, tx, targetClasses); err != nil {
		finalErr = err
		return err
	}

	studentClasses, studentPromotions, updatedStudents, successCount, failedCount := buildStudentMovements(
		sourceStudents, sourceClasses, req.Promotions, sourceYear.ID, targetYear.ID, newClassMap, now, lookups,
	)

	if err := s.commitPromotionChangesTx(ctx, tx, sourceYear.ID, studentClasses, studentPromotions, updatedStudents); err != nil {
		finalErr = err
		return err
	}

	newJob.SuccessStudents = successCount
	newJob.FailedStudents = failedCount

	if err := tx.Commit(); err != nil {
		finalErr = err
		return ErrSystemFail
	}

	return nil
}

func (s *service) preparePromotionJob(
	ctx context.Context,
	id string,
	req FinalizePromotionRequest,
) (*AcademicYear, *AcademicYear, *PromotionJob, error) {
	sourceYear, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, nil, nil, ErrAcademicYearNotFound
	}
	if sourceYear.Status != StatusPendingPromotion {
		return nil, nil, nil, ErrPromotionNotReady
	}

	targetYear, err := s.repo.FindByID(ctx, req.TargetYearID)
	if err != nil {
		return nil, nil, nil, ErrTargetYearNotFound
	}

	job, err := s.repo.GetPromotionJob(ctx, sourceYear.ID)
	if err != nil {
		return nil, nil, nil, ErrSystemFail
	}
	if job != nil && (job.Status == JobStatusRunning || job.Status == JobStatusDone) {
		return nil, nil, nil, ErrPromotionAlreadyRunning
	}

	now := time.Now()
	newJob := &PromotionJob{
		ID:             uuid.New().String(),
		AcademicYearID: sourceYear.ID,
		Status:         JobStatusRunning,
		TotalStudents:  len(req.Promotions),
		StartedAt:      &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.CreatePromotionJob(ctx, newJob); err != nil {
		slog.Error("Failed to create promotion job", "error", err)
		return nil, nil, nil, ErrSystemFail
	}

	return sourceYear, targetYear, newJob, nil
}

func (s *service) newPromotionLookups(ctx context.Context) promotionLookups {
	levelCache := make(map[int]struct {
		id   string
		name string
		ok   bool
	})
	majorCodeCache := make(map[string]string)

	return promotionLookups{
		getLevelCached: func(grade int) (string, string, bool) {
			if cached, found := levelCache[grade]; found {
				return cached.id, cached.name, cached.ok
			}
			lid, lname, err := s.classRepo.GetLevelByGrade(ctx, grade)
			entry := struct {
				id   string
				name string
				ok   bool
			}{id: lid, name: lname, ok: err == nil}
			levelCache[grade] = entry
			return entry.id, entry.name, entry.ok
		},
		getMajorCodeCached: func(majorID string) string {
			if mc, found := majorCodeCache[majorID]; found {
				return mc
			}
			mc, err := s.classRepo.GetMajorCodeByID(ctx, majorID)
			if err != nil {
				return ""
			}
			majorCodeCache[majorID] = mc
			return mc
		},
	}
}

func cloneClassesForPromotion(
	sourceClasses []*class.Class,
	targetYearID string,
	now time.Time,
	lookups promotionLookups,
) ([]*class.Class, map[string]string) {
	var targetClasses []*class.Class
	newClassMap := make(map[string]string)

	buildTargetClass := func(c *class.Class, targetGrade int, levelID, levelName string) *class.Class {
		majorCode := ""
		if c.MajorID != nil {
			majorCode = lookups.getMajorCodeCached(*c.MajorID)
		}
		return &class.Class{
			ID:                uuid.New().String(),
			AcademicYearID:    targetYearID,
			MajorID:           c.MajorID,
			LevelID:           levelID,
			GradeLevel:        targetGrade,
			ClassNumber:       c.ClassNumber,
			ClassName:         fmt.Sprintf("%s %s %d", levelName, majorCode, c.ClassNumber),
			Classroom:         nil,
			Capacity:          c.Capacity,
			HomeroomTeacherID: nil,
			IsActive:          true,
			CreatedAt:         now,
			UpdatedAt:         now,
		}
	}

	for _, c := range sourceClasses {
		newGrade := c.GradeLevel + 1
		if newGrade > 12 {
			continue
		}
		levelID, levelName, ok := lookups.getLevelCached(newGrade)
		if !ok {
			continue
		}
		newClass := buildTargetClass(c, newGrade, levelID, levelName)
		targetClasses = append(targetClasses, newClass)
		newClassMap[promotionClassKey(newGrade, c.MajorID, c.ClassNumber)] = newClass.ID
	}

	// Tambahkan kelas target bagi siswa tinggal kelas pada grade yang sama.
	for _, c := range sourceClasses {
		key := promotionClassKey(c.GradeLevel, c.MajorID, c.ClassNumber)
		if _, exists := newClassMap[key]; !exists {
			levelID, levelName, _ := lookups.getLevelCached(c.GradeLevel)
			newClass := buildTargetClass(c, c.GradeLevel, levelID, levelName)
			targetClasses = append(targetClasses, newClass)
			newClassMap[key] = newClass.ID
		}
	}

	return targetClasses, newClassMap
}

func buildStudentMovements(
	sourceStudents []*student.Student,
	sourceClasses []*class.Class,
	promotions []StudentPromotion,
	sourceYearID, targetYearID string,
	newClassMap map[string]string,
	now time.Time,
	lookups promotionLookups,
) ([]*student.StudentClass, []*StudentPromotionHistory, []*student.Student, int, int) {
	classMap := make(map[string]*class.Class, len(sourceClasses))
	for _, c := range sourceClasses {
		classMap[c.ID] = c
	}

	promoReqMap := make(map[string]string, len(promotions))
	for _, p := range promotions {
		promoReqMap[p.StudentID] = p.Status
	}

	var studentClasses []*student.StudentClass
	var studentPromotions []*StudentPromotionHistory
	var updatedStudents []*student.Student
	successCount := 0
	failedCount := 0

	for _, st := range sourceStudents {
		statusReq, ok := promoReqMap[st.ID]
		if !ok {
			failedCount++
			continue
		}

		oldClassID := st.CurrentClassID
		var oldClass *class.Class
		if oldClassID != nil {
			oldClass = classMap[*oldClassID]
		}

		var targetClassID *string
		newStudentStatus := st.Status
		newLevelID := st.ClassLevel
		promoStatus := PromotionStatusFailed

		switch statusReq {
		case PromotionStatusPromoted:
			promoStatus = PromotionStatusPromoted
			successCount++
			if oldClass != nil {
				newGrade := oldClass.GradeLevel + 1
				if ncid, exists := newClassMap[promotionClassKey(newGrade, oldClass.MajorID, oldClass.ClassNumber)]; exists {
					targetClassID = &ncid
					if lid, _, found := lookups.getLevelCached(newGrade); found && lid != "" {
						levelCopy := lid
						newLevelID = &levelCopy
					}
				}
			}
		case PromotionStatusGraduated:
			promoStatus = PromotionStatusGraduated
			newStudentStatus = student.StudentGraduated
			successCount++
		case PromotionStatusRetained:
			promoStatus = PromotionStatusRetained
			successCount++
			if oldClass != nil {
				if ncid, exists := newClassMap[promotionClassKey(oldClass.GradeLevel, oldClass.MajorID, oldClass.ClassNumber)]; exists {
					targetClassID = &ncid
				}
			}
		default:
			promoStatus = PromotionStatusFailed
			failedCount++
		}

		studentPromotions = append(studentPromotions, &StudentPromotionHistory{
			ID:                 uuid.New().String(),
			StudentID:          st.ID,
			FromClassID:        oldClassID,
			ToClassID:          targetClassID,
			FromAcademicYearID: sourceYearID,
			ToAcademicYearID:   &targetYearID,
			Status:             promoStatus,
			CreatedAt:          now,
		})

		if targetClassID != nil {
			studentClasses = append(studentClasses, &student.StudentClass{
				ID:             uuid.New().String(),
				StudentID:      st.ID,
				ClassID:        *targetClassID,
				AcademicYearID: targetYearID,
				IsActive:       true,
				CreatedAt:      now,
			})
		}

		st.ClassLevel = newLevelID
		st.Status = newStudentStatus
		updatedStudents = append(updatedStudents, st)
	}

	return studentClasses, studentPromotions, updatedStudents, successCount, failedCount
}

func (s *service) commitPromotionChangesTx(
	ctx context.Context,
	tx *sql.Tx,
	sourceYearID string,
	studentClasses []*student.StudentClass,
	studentPromotions []*StudentPromotionHistory,
	updatedStudents []*student.Student,
) error {
	if err := s.studentRepo.InsertStudentClassesBatchTx(ctx, tx, studentClasses); err != nil {
		return err
	}
	if err := s.repo.InsertPromotionsBatchTx(ctx, tx, studentPromotions); err != nil {
		return err
	}
	if err := s.studentRepo.UpdateLevelAndStatusBatchTx(ctx, tx, updatedStudents); err != nil {
		return err
	}
	if err := s.repo.UpdatePromotionCompletedAtTx(ctx, tx, sourceYearID); err != nil {
		return err
	}
	return s.repo.UpdateStatusTx(ctx, tx, sourceYearID, StatusFinished)
}

func promotionClassKey(grade int, majorID *string, classNumber int) string {
	return fmt.Sprintf("%d_%s_%d", grade, optionalStringVal(majorID), classNumber)
}

func optionalStringVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
