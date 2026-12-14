-- ============================================================
-- Migration 044: Add subject_id to class_announcements & topics
-- Isolates announcements and material topics per subject in a rombel
-- ============================================================

ALTER TABLE class_announcements
    ADD COLUMN subject_id CHAR(36) NULL DEFAULT NULL AFTER class_id;

ALTER TABLE class_announcements
    ADD INDEX idx_class_announcements_class_subject (class_id, subject_id);

-- Backfill existing announcements with the author's assigned subject in that class
UPDATE class_announcements a
JOIN teachers t ON t.user_id = a.author_user_id AND t.deleted_at IS NULL
JOIN (
    SELECT class_id, teacher_id, MIN(subject_id) AS subject_id
    FROM teacher_subject_classes
    WHERE deleted_at IS NULL
    GROUP BY class_id, teacher_id
) tsc ON tsc.class_id = a.class_id AND tsc.teacher_id = t.id
SET a.subject_id = tsc.subject_id
WHERE a.subject_id IS NULL;

ALTER TABLE topics
    ADD COLUMN subject_id CHAR(36) NULL DEFAULT NULL AFTER class_id;

ALTER TABLE topics
    ADD INDEX idx_topics_class_subject (class_id, subject_id);

-- Backfill existing topics with the subject_id of materials using that topic in that class
UPDATE topics tp
JOIN (
    SELECT mc.class_id, m.topic, MIN(m.subject_id) AS subject_id
    FROM materials m
    JOIN material_classes mc ON mc.material_id = m.id
    WHERE m.deleted_at IS NULL AND mc.deleted_at IS NULL AND m.subject_id IS NOT NULL
    GROUP BY mc.class_id, m.topic
) ms ON ms.class_id = tp.class_id AND ms.topic = tp.name
SET tp.subject_id = ms.subject_id
WHERE tp.subject_id IS NULL;
