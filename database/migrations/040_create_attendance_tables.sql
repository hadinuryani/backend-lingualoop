-- ============================================================
-- Migration 040: Tabel Absensi Pertemuan QR, Rekap, & Pengajuan Izin Siswa
-- ============================================================

CREATE TABLE IF NOT EXISTS attendance_sessions (
    id                  CHAR(36) PRIMARY KEY,
    class_id            CHAR(36) NOT NULL,
    subject_id          CHAR(36) NOT NULL,
    teacher_id          CHAR(36) NOT NULL,
    academic_year_id    CHAR(36) NOT NULL,
    meeting_number      INT NOT NULL,
    title               VARCHAR(255) NOT NULL,
    session_date        DATE NOT NULL,
    start_time          VARCHAR(10) NOT NULL DEFAULT '07:00',
    end_time            VARCHAR(10) NOT NULL DEFAULT '08:30',
    qr_token            VARCHAR(120) NOT NULL,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    latitude            DECIMAL(10,7) NULL,
    longitude           DECIMAL(10,7) NULL,
    radius_meters       INT NOT NULL DEFAULT 10,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    UNIQUE KEY uk_attendance_qr_token (qr_token),
    UNIQUE KEY uk_attendance_class_subject_meeting (class_id, subject_id, academic_year_id, meeting_number),
    INDEX idx_att_sessions_class (class_id),
    INDEX idx_att_sessions_subject (subject_id),
    INDEX idx_att_sessions_teacher (teacher_id),
    INDEX idx_att_sessions_active (is_active),

    CONSTRAINT fk_att_sessions_class FOREIGN KEY (class_id)
        REFERENCES classes(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_att_sessions_subject FOREIGN KEY (subject_id)
        REFERENCES subjects(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_att_sessions_teacher FOREIGN KEY (teacher_id)
        REFERENCES teachers(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_att_sessions_academic_year FOREIGN KEY (academic_year_id)
        REFERENCES academic_years(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS attendance_records (
    id                  CHAR(36) PRIMARY KEY,
    session_id          CHAR(36) NOT NULL,
    student_id          CHAR(36) NOT NULL,
    status              ENUM('H', 'I', 'S', 'A') NOT NULL DEFAULT 'A',
    source              ENUM('QR', 'MANUAL', 'LEAVE') NOT NULL DEFAULT 'MANUAL',
    distance_meters     DOUBLE NULL,
    scanned_at          DATETIME NULL,
    note                VARCHAR(255) NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    UNIQUE KEY uk_attendance_record_session_student (session_id, student_id),
    INDEX idx_att_records_session (session_id),
    INDEX idx_att_records_student (student_id),
    INDEX idx_att_records_status (status),

    CONSTRAINT fk_att_records_session FOREIGN KEY (session_id)
        REFERENCES attendance_sessions(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_att_records_student FOREIGN KEY (student_id)
        REFERENCES students(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS attendance_leave_requests (
    id                  CHAR(36) PRIMARY KEY,
    student_id          CHAR(36) NOT NULL,
    class_id            CHAR(36) NOT NULL,
    leave_type          ENUM('I', 'S') NOT NULL,
    start_date          DATE NOT NULL,
    end_date            DATE NOT NULL,
    reason              TEXT NOT NULL,
    attachment_url      TEXT NULL,
    attachment_name     VARCHAR(255) NULL,
    approval_status     ENUM('PENDING', 'APPROVED', 'REJECTED') NOT NULL DEFAULT 'PENDING',
    reviewed_by         CHAR(36) NULL,
    reviewed_at         DATETIME NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    INDEX idx_att_leave_student (student_id),
    INDEX idx_att_leave_class (class_id),
    INDEX idx_att_leave_status (approval_status),

    CONSTRAINT fk_att_leave_student FOREIGN KEY (student_id)
        REFERENCES students(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_att_leave_class FOREIGN KEY (class_id)
        REFERENCES classes(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_att_leave_reviewer FOREIGN KEY (reviewed_by)
        REFERENCES teachers(id) ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
