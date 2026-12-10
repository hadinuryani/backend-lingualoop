-- ============================================================
-- Migration 037: Optimize Indexes & Add Missing Constraints
-- 

-- 1. assignment_classes: idx_ac_assignment sudah di-cover oleh 
--    UNIQUE KEY uk_assignment_classes (assignment_id, class_id)
DROP INDEX idx_ac_assignment ON assignment_classes;

-- 2. material_classes: idx_mc_material sudah di-cover oleh
--    UNIQUE KEY uk_material_classes (material_id, class_id)
DROP INDEX idx_mc_material ON material_classes;

-- 3. student_assignments: idx_sa_assignment sudah di-cover oleh
--    UNIQUE KEY uk_student_assignments (assignment_id, student_id)
DROP INDEX idx_sa_assignment ON student_assignments;

-- 4. student_answers: idx_sa_answers_sa sudah di-cover oleh
--    UNIQUE KEY uk_student_answers (student_assignment_id, question_id)
DROP INDEX idx_sa_answers_sa ON student_answers;

-- 5. student_assignments: boolean standalone index tidak efektif
--    (selektivitas terlalu rendah, 50/50)
DROP INDEX idx_sa_is_late ON student_assignments;

-- 6. student_answers: boolean standalone index tidak efektif
DROP INDEX idx_sa_answers_is_correct ON student_answers;

-- 7. questions: sort_order standalone tidak berguna, akan diganti
--    dengan composite index (assignment_id, sort_order)
DROP INDEX idx_questions_sort ON questions;


-- ============================================================
-- BAGIAN 2: TAMBAH INDEX BARU UNTUK PERFORMA
-- Berdasarkan analisis pola query aktual di repository Go.
-- ============================================================

-- 1. users: Login query selalu WHERE email/username = ? AND deleted_at IS NULL
--    Covering index mengeliminasi random I/O untuk cek deleted_at
CREATE INDEX idx_users_email_deleted ON users (email, deleted_at);
CREATE INDEX idx_users_username_deleted ON users (username, deleted_at);

-- 2. teachers: Semua query list/detail filter deleted_at IS NULL
CREATE INDEX idx_teachers_deleted ON teachers (deleted_at);

-- 3. students: Sama seperti teachers
CREATE INDEX idx_students_deleted ON students (deleted_at);

-- 4. questions: Query soal selalu WHERE assignment_id = ? ORDER BY sort_order
--    Menggantikan idx_questions_sort yang dihapus di atas
CREATE INDEX idx_questions_assignment_sort ON questions (assignment_id, sort_order);

-- 5. class_announcements: Query utama ORDER BY is_pinned DESC, created_at DESC
--    Mengeliminasi filesort pada listing pengumuman kelas
CREATE INDEX idx_announcements_class_pinned_created 
    ON class_announcements (class_id, is_pinned DESC, created_at DESC);

-- 6. student_classes: Query gradebook/assignment "siswa di kelas X tahun Y"
CREATE INDEX idx_sc_class_year ON student_classes (class_id, academic_year_id);

-- 7. question_bank_items: Query bank soal WHERE teacher_id = ? AND deleted_at IS NULL
CREATE INDEX idx_qbi_teacher_deleted ON question_bank_items (teacher_id, deleted_at);

-- 8. announcement_comments: Query komentar ORDER BY created_at per announcement
CREATE INDEX idx_comments_announcement_created 
    ON announcement_comments (announcement_id, created_at);


-- ============================================================
-- BAGIAN 3: TAMBAH FOREIGN KEY CONSTRAINTS YANG HILANG
-- Menjaga referential integrity agar tidak ada orphaned data.
-- ============================================================

-- 1. schedules: Tidak punya FK sama sekali (migration 027)
ALTER TABLE schedules
    MODIFY COLUMN academic_year_id CHAR(36) NOT NULL;

ALTER TABLE schedules
    ADD CONSTRAINT fk_schedules_academic_year 
        FOREIGN KEY (academic_year_id) REFERENCES academic_years(id) 
        ON DELETE CASCADE ON UPDATE CASCADE,
    ADD CONSTRAINT fk_schedules_class 
        FOREIGN KEY (class_id) REFERENCES classes(id) 
        ON DELETE CASCADE ON UPDATE CASCADE,
    ADD CONSTRAINT fk_schedules_subject 
        FOREIGN KEY (subject_id) REFERENCES subjects(id) 
        ON DELETE CASCADE ON UPDATE CASCADE,
    ADD CONSTRAINT fk_schedules_teacher 
        FOREIGN KEY (teacher_id) REFERENCES teachers(id) 
        ON DELETE CASCADE ON UPDATE CASCADE;

-- 2. majors.logo_file_id: FK dikomentari di migration 025
ALTER TABLE majors 
    ADD CONSTRAINT fk_majors_logo 
        FOREIGN KEY (logo_file_id) REFERENCES files(id) 
        ON DELETE SET NULL ON UPDATE CASCADE;

-- 3. question_bank_topics.teacher_id: Tidak ada FK ke teachers
ALTER TABLE question_bank_topics
    ADD CONSTRAINT fk_qbt_teacher 
        FOREIGN KEY (teacher_id) REFERENCES teachers(id) 
        ON DELETE CASCADE ON UPDATE CASCADE;

-- 4. question_bank_items.teacher_id: Tidak ada FK ke teachers
ALTER TABLE question_bank_items
    ADD CONSTRAINT fk_qbi_teacher 
        FOREIGN KEY (teacher_id) REFERENCES teachers(id) 
        ON DELETE CASCADE ON UPDATE CASCADE;
