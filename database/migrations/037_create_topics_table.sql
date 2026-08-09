-- ============================================================
-- Migration 037: Tabel Topics (Topik Materi per Kelas)
-- Master data topik materi pelajaran, satu topik per kelas
-- ============================================================

CREATE TABLE IF NOT EXISTS topics (
    id              CHAR(36) PRIMARY KEY,
    class_id        CHAR(36) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    sort_order      INT NOT NULL DEFAULT 0,
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME NULL DEFAULT NULL,

    INDEX idx_topics_class (class_id),
    INDEX idx_topics_name (class_id, name),

    CONSTRAINT fk_topics_class FOREIGN KEY (class_id)
        REFERENCES classes(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Migrasi data: auto-create topic records dari data yang sudah ada di materials.topic
INSERT INTO topics (id, class_id, name, sort_order, created_at, updated_at)
SELECT 
    UUID() as id,
    mc.class_id,
    m.topic as name,
    0 as sort_order,
    MIN(m.created_at) as created_at,
    NOW() as updated_at
FROM materials m
JOIN material_classes mc ON mc.material_id = m.id
WHERE m.deleted_at IS NULL 
  AND mc.deleted_at IS NULL 
  AND m.topic IS NOT NULL 
  AND TRIM(m.topic) != '' 
  AND TRIM(m.topic) != 'Tidak ada topik'
GROUP BY mc.class_id, m.topic;
