-- ============================================================
-- Migration 041: Tabel Notifikasi Siswa
-- ============================================================

CREATE TABLE IF NOT EXISTS student_notifications (
    id                  CHAR(36) PRIMARY KEY,
    student_id          CHAR(36) NOT NULL,
    type                ENUM('TASK', 'ANNOUNCEMENT', 'GRADE', 'ATTENDANCE') NOT NULL,
    category_label      VARCHAR(50) NOT NULL,
    subject_name        VARCHAR(150) NOT NULL,
    title               VARCHAR(255) NOT NULL,
    message             TEXT NOT NULL,
    is_urgent           BOOLEAN NOT NULL DEFAULT FALSE,
    target_route        VARCHAR(100) NULL,
    target_id           CHAR(36) NULL,
    is_read             BOOLEAN NOT NULL DEFAULT FALSE,
    read_at             DATETIME NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    INDEX idx_sn_student (student_id),
    INDEX idx_sn_student_read (student_id, is_read),
    INDEX idx_sn_type (type),

    CONSTRAINT fk_sn_student FOREIGN KEY (student_id)
        REFERENCES students(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
