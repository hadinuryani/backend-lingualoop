-- ============================================================
-- Migration 039: Tabel Catatan Wali Kelas & Preferensi Notifikasi Guru
-- ============================================================

CREATE TABLE IF NOT EXISTS homeroom_feedbacks (
    id                  CHAR(36) PRIMARY KEY,
    class_id            CHAR(36) NOT NULL,
    teacher_id          CHAR(36) NOT NULL,
    student_id          CHAR(36) NOT NULL,
    category            VARCHAR(50) NOT NULL DEFAULT 'Akademik',
    notes               TEXT NOT NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    INDEX idx_homeroom_feedbacks_class (class_id),
    INDEX idx_homeroom_feedbacks_student (student_id),

    CONSTRAINT fk_hf_class FOREIGN KEY (class_id)
        REFERENCES classes(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_hf_teacher FOREIGN KEY (teacher_id)
        REFERENCES teachers(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_hf_student FOREIGN KEY (student_id)
        REFERENCES students(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS teacher_notification_preferences (
    teacher_id          CHAR(36) PRIMARY KEY,
    email_assignments   BOOLEAN NOT NULL DEFAULT TRUE,
    email_messages      BOOLEAN NOT NULL DEFAULT TRUE,
    push_reminders      BOOLEAN NOT NULL DEFAULT TRUE,
    weekly_digest       BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_tnp_teacher FOREIGN KEY (teacher_id)
        REFERENCES teachers(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
