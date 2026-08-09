-- ============================================================
-- Migration 038: Tabel Assignment Comments
-- Fitur Komentar Tugas & Ujian untuk Guru dan Murid
-- ============================================================

CREATE TABLE IF NOT EXISTS assignment_comments (
    id                  CHAR(36) PRIMARY KEY,
    assignment_id       CHAR(36) NOT NULL,
    author_user_id      CHAR(36) NOT NULL,
    parent_id           CHAR(36) NULL DEFAULT NULL,
    content             TEXT NOT NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    INDEX idx_assignment_comments_assignment (assignment_id),
    INDEX idx_assignment_comments_author (author_user_id),
    INDEX idx_assignment_comments_parent (parent_id),

    CONSTRAINT fk_assignment_comments_assignment FOREIGN KEY (assignment_id)
        REFERENCES assignments(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_assignment_comments_author FOREIGN KEY (author_user_id)
        REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_assignment_comments_parent FOREIGN KEY (parent_id)
        REFERENCES assignment_comments(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
