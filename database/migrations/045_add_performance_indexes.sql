-- ============================================================
-- Migration 042: Add Composite Performance Indexes
-- Idempotent version: aman dijalankan ulang di MySQL 8 & TiDB.
-- ============================================================

-- student_notifications
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_notifications' AND INDEX_NAME = 'idx_sn_student_deleted_created'),
    'SELECT 1',
    'CREATE INDEX idx_sn_student_deleted_created ON student_notifications (student_id, deleted_at, created_at DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_notifications' AND INDEX_NAME = 'idx_sn_student_read_deleted'),
    'SELECT 1',
    'CREATE INDEX idx_sn_student_read_deleted ON student_notifications (student_id, is_read, deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- attendance_sessions & records & leave requests
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'attendance_sessions' AND INDEX_NAME = 'idx_att_sessions_lookup'),
    'SELECT 1',
    'CREATE INDEX idx_att_sessions_lookup ON attendance_sessions (class_id, deleted_at, subject_id, session_date DESC, meeting_number DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'attendance_records' AND INDEX_NAME = 'idx_att_records_session_student_del'),
    'SELECT 1',
    'CREATE INDEX idx_att_records_session_student_del ON attendance_records (session_id, student_id, deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'attendance_leave_requests' AND INDEX_NAME = 'idx_att_leave_student_del_created'),
    'SELECT 1',
    'CREATE INDEX idx_att_leave_student_del_created ON attendance_leave_requests (student_id, deleted_at, created_at DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'attendance_leave_requests' AND INDEX_NAME = 'idx_att_leave_class_del_created'),
    'SELECT 1',
    'CREATE INDEX idx_att_leave_class_del_created ON attendance_leave_requests (class_id, deleted_at, created_at DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- announcements & comments
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'class_announcements' AND INDEX_NAME = 'idx_announcements_class_del_pin_created'),
    'SELECT 1',
    'CREATE INDEX idx_announcements_class_del_pin_created ON class_announcements (class_id, deleted_at, is_pinned DESC, created_at DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'announcement_comments' AND INDEX_NAME = 'idx_ann_comments_del_created'),
    'SELECT 1',
    'CREATE INDEX idx_ann_comments_del_created ON announcement_comments (announcement_id, deleted_at, created_at ASC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'assignment_comments' AND INDEX_NAME = 'idx_asg_comments_del_created'),
    'SELECT 1',
    'CREATE INDEX idx_asg_comments_del_created ON assignment_comments (assignment_id, deleted_at, created_at ASC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- assignments & student_assignments
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'assignments' AND INDEX_NAME = 'idx_assignments_year_sem_del_status_sub'),
    'SELECT 1',
    'CREATE INDEX idx_assignments_year_sem_del_status_sub ON assignments (academic_year_id, semester, deleted_at, status, subject_id)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'assignments' AND INDEX_NAME = 'idx_assignments_teacher_del'),
    'SELECT 1',
    'CREATE INDEX idx_assignments_teacher_del ON assignments (teacher_id, deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_assignments' AND INDEX_NAME = 'idx_sa_assignment_del_status_sub'),
    'SELECT 1',
    'CREATE INDEX idx_sa_assignment_del_status_sub ON student_assignments (assignment_id, deleted_at, status, submitted_at DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_assignments' AND INDEX_NAME = 'idx_sa_student_del_asg_status'),
    'SELECT 1',
    'CREATE INDEX idx_sa_student_del_asg_status ON student_assignments (student_id, deleted_at, assignment_id, status)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- student_classes, teacher_subject_classes, schedules
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_classes' AND INDEX_NAME = 'idx_sc_class_year_active_del_std'),
    'SELECT 1',
    'CREATE INDEX idx_sc_class_year_active_del_std ON student_classes (class_id, academic_year_id, is_active, deleted_at, student_id)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'teacher_subject_classes' AND INDEX_NAME = 'idx_tsc_class_year_status_del_sub'),
    'SELECT 1',
    'CREATE INDEX idx_tsc_class_year_status_del_sub ON teacher_subject_classes (class_id, academic_year_id, status, deleted_at, subject_id)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'teacher_subject_classes' AND INDEX_NAME = 'idx_tsc_class_teacher_year_del_sub'),
    'SELECT 1',
    'CREATE INDEX idx_tsc_class_teacher_year_del_sub ON teacher_subject_classes (class_id, teacher_id, academic_year_id, deleted_at, subject_id)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'schedules' AND INDEX_NAME = 'idx_schedules_class_year_del_day_period'),
    'SELECT 1',
    'CREATE INDEX idx_schedules_class_year_del_day_period ON schedules (class_id, academic_year_id, deleted_at, day, period)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- homeroom_feedbacks & files
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'homeroom_feedbacks' AND INDEX_NAME = 'idx_hf_student_class_del_created'),
    'SELECT 1',
    'CREATE INDEX idx_hf_student_class_del_created ON homeroom_feedbacks (student_id, class_id, deleted_at, created_at DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'files' AND INDEX_NAME = 'idx_files_storage_path_del'),
    'SELECT 1',
    'CREATE INDEX idx_files_storage_path_del ON files (storage_path(191), deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
