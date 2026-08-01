-- ============================================================
-- Migration 032: Tabel Class Announcements, Comments, Polls & Attachments
-- Fitur Pengumuman Kelas untuk Guru dan Murid
-- ============================================================

-- 1. Tabel Utama Pengumuman Kelas
CREATE TABLE IF NOT EXISTS class_announcements (
    id                  CHAR(36) PRIMARY KEY,
    class_id            CHAR(36) NOT NULL,
    author_user_id      CHAR(36) NOT NULL,
    content             MEDIUMTEXT NOT NULL,
    is_pinned           TINYINT(1) NOT NULL DEFAULT 0,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    INDEX idx_announcements_class (class_id),
    INDEX idx_announcements_author (author_user_id),
    INDEX idx_announcements_created (created_at),

    CONSTRAINT fk_announcements_class FOREIGN KEY (class_id)
        REFERENCES classes(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_announcements_author FOREIGN KEY (author_user_id)
        REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. Tabel Lampiran File/Link Pengumuman
CREATE TABLE IF NOT EXISTS announcement_attachments (
    id                  CHAR(36) PRIMARY KEY,
    announcement_id     CHAR(36) NOT NULL,
    type                VARCHAR(50) NOT NULL DEFAULT 'document',
    name                VARCHAR(255) NOT NULL,
    url                 TEXT NULL,
    file_path           VARCHAR(255) NULL,
    size                VARCHAR(50) NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    INDEX idx_attachments_announcement (announcement_id),

    CONSTRAINT fk_attachments_announcement FOREIGN KEY (announcement_id)
        REFERENCES class_announcements(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. Tabel Polling / Pemungutan Suara Pengumuman
CREATE TABLE IF NOT EXISTS announcement_polls (
    id                  CHAR(36) PRIMARY KEY,
    announcement_id     CHAR(36) NOT NULL,
    question            VARCHAR(255) NOT NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE KEY uk_announcement_poll (announcement_id),

    CONSTRAINT fk_polls_announcement FOREIGN KEY (announcement_id)
        REFERENCES class_announcements(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. Tabel Opsi Polling
CREATE TABLE IF NOT EXISTS announcement_poll_options (
    id                  CHAR(36) PRIMARY KEY,
    poll_id             CHAR(36) NOT NULL,
    option_text         VARCHAR(255) NOT NULL,
    option_order        INT NOT NULL DEFAULT 0,

    INDEX idx_poll_options (poll_id),

    CONSTRAINT fk_poll_options_poll FOREIGN KEY (poll_id)
        REFERENCES announcement_polls(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. Tabel Voting / Suara User pada Polling
CREATE TABLE IF NOT EXISTS announcement_poll_votes (
    id                  CHAR(36) PRIMARY KEY,
    poll_id             CHAR(36) NOT NULL,
    option_id           CHAR(36) NOT NULL,
    user_id             CHAR(36) NOT NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE KEY uk_poll_user (poll_id, user_id),
    INDEX idx_poll_votes_option (option_id),

    CONSTRAINT fk_poll_votes_poll FOREIGN KEY (poll_id)
        REFERENCES announcement_polls(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_poll_votes_option FOREIGN KEY (option_id)
        REFERENCES announcement_poll_options(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_poll_votes_user FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. Tabel Komentar Pengumuman (Termasuk nested replies)
CREATE TABLE IF NOT EXISTS announcement_comments (
    id                  CHAR(36) PRIMARY KEY,
    announcement_id     CHAR(36) NOT NULL,
    author_user_id      CHAR(36) NOT NULL,
    parent_id           CHAR(36) NULL DEFAULT NULL,
    content             TEXT NOT NULL,
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          DATETIME NULL DEFAULT NULL,

    INDEX idx_comments_announcement (announcement_id),
    INDEX idx_comments_author (author_user_id),
    INDEX idx_comments_parent (parent_id),

    CONSTRAINT fk_comments_announcement FOREIGN KEY (announcement_id)
        REFERENCES class_announcements(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_comments_author FOREIGN KEY (author_user_id)
        REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_comments_parent FOREIGN KEY (parent_id)
        REFERENCES announcement_comments(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
