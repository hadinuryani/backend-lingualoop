-- ============================================================
-- Migration 037: Optimize Indexes & Add Missing Constraints
-- Idempotent version: aman dijalankan ulang bila index/FK sudah berubah.
-- ============================================================

-- BAGIAN 1: HAPUS INDEX REDUNDAN / TIDAK EFEKTIF (jika masih ada)
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'assignment_classes' AND INDEX_NAME = 'idx_ac_assignment'),
    'DROP INDEX idx_ac_assignment ON assignment_classes',
    'SELECT 1'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'material_classes' AND INDEX_NAME = 'idx_mc_material'),
    'DROP INDEX idx_mc_material ON material_classes',
    'SELECT 1'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_assignments' AND INDEX_NAME = 'idx_sa_assignment'),
    'DROP INDEX idx_sa_assignment ON student_assignments',
    'SELECT 1'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_answers' AND INDEX_NAME = 'idx_sa_answers_sa'),
    'DROP INDEX idx_sa_answers_sa ON student_answers',
    'SELECT 1'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_assignments' AND INDEX_NAME = 'idx_sa_is_late'),
    'DROP INDEX idx_sa_is_late ON student_assignments',
    'SELECT 1'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_answers' AND INDEX_NAME = 'idx_sa_answers_is_correct'),
    'DROP INDEX idx_sa_answers_is_correct ON student_answers',
    'SELECT 1'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'questions' AND INDEX_NAME = 'idx_questions_sort'),
    'DROP INDEX idx_questions_sort ON questions',
    'SELECT 1'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- BAGIAN 2: TAMBAH INDEX BARU UNTUK PERFORMA (jika belum ada)
SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND INDEX_NAME = 'idx_users_email_deleted'),
    'SELECT 1',
    'CREATE INDEX idx_users_email_deleted ON users (email, deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND INDEX_NAME = 'idx_users_username_deleted'),
    'SELECT 1',
    'CREATE INDEX idx_users_username_deleted ON users (username, deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'teachers' AND INDEX_NAME = 'idx_teachers_deleted'),
    'SELECT 1',
    'CREATE INDEX idx_teachers_deleted ON teachers (deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'students' AND INDEX_NAME = 'idx_students_deleted'),
    'SELECT 1',
    'CREATE INDEX idx_students_deleted ON students (deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'questions' AND INDEX_NAME = 'idx_questions_assignment_sort'),
    'SELECT 1',
    'CREATE INDEX idx_questions_assignment_sort ON questions (assignment_id, sort_order)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'class_announcements' AND INDEX_NAME = 'idx_announcements_class_pinned_created'),
    'SELECT 1',
    'CREATE INDEX idx_announcements_class_pinned_created ON class_announcements (class_id, is_pinned DESC, created_at DESC)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'student_classes' AND INDEX_NAME = 'idx_sc_class_year'),
    'SELECT 1',
    'CREATE INDEX idx_sc_class_year ON student_classes (class_id, academic_year_id)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'question_bank_items' AND INDEX_NAME = 'idx_qbi_teacher_deleted'),
    'SELECT 1',
    'CREATE INDEX idx_qbi_teacher_deleted ON question_bank_items (teacher_id, deleted_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'announcement_comments' AND INDEX_NAME = 'idx_comments_announcement_created'),
    'SELECT 1',
    'CREATE INDEX idx_comments_announcement_created ON announcement_comments (announcement_id, created_at)'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- BAGIAN 3: TAMBAH FOREIGN KEY CONSTRAINTS YANG HILANG (jika belum ada)
ALTER TABLE schedules
    MODIFY COLUMN academic_year_id CHAR(36) NOT NULL;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'schedules' AND CONSTRAINT_NAME = 'fk_schedules_academic_year'),
    'SELECT 1',
    'ALTER TABLE schedules ADD CONSTRAINT fk_schedules_academic_year FOREIGN KEY (academic_year_id) REFERENCES academic_years(id) ON DELETE CASCADE ON UPDATE CASCADE'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'schedules' AND CONSTRAINT_NAME = 'fk_schedules_class'),
    'SELECT 1',
    'ALTER TABLE schedules ADD CONSTRAINT fk_schedules_class FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE ON UPDATE CASCADE'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'schedules' AND CONSTRAINT_NAME = 'fk_schedules_subject'),
    'SELECT 1',
    'ALTER TABLE schedules ADD CONSTRAINT fk_schedules_subject FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE ON UPDATE CASCADE'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'schedules' AND CONSTRAINT_NAME = 'fk_schedules_teacher'),
    'SELECT 1',
    'ALTER TABLE schedules ADD CONSTRAINT fk_schedules_teacher FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE CASCADE ON UPDATE CASCADE'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'majors' AND CONSTRAINT_NAME = 'fk_majors_logo'),
    'SELECT 1',
    'ALTER TABLE majors ADD CONSTRAINT fk_majors_logo FOREIGN KEY (logo_file_id) REFERENCES files(id) ON DELETE SET NULL ON UPDATE CASCADE'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

ALTER TABLE question_bank_topics
    MODIFY COLUMN teacher_id CHAR(36) NOT NULL;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'question_bank_topics' AND CONSTRAINT_NAME = 'fk_qbt_teacher'),
    'SELECT 1',
    'ALTER TABLE question_bank_topics ADD CONSTRAINT fk_qbt_teacher FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE CASCADE ON UPDATE CASCADE'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

ALTER TABLE question_bank_items
    MODIFY COLUMN teacher_id CHAR(36) NOT NULL;

SET @sql = (SELECT IF(
    EXISTS(SELECT 1 FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'question_bank_items' AND CONSTRAINT_NAME = 'fk_qbi_teacher'),
    'SELECT 1',
    'ALTER TABLE question_bank_items ADD CONSTRAINT fk_qbi_teacher FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE CASCADE ON UPDATE CASCADE'
));
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
