-- Migration 034: Add optimization indexes for assignments and questions queries
CREATE INDEX IF NOT EXISTS idx_questions_assignment_deleted ON questions (assignment_id, deleted_at);
CREATE INDEX IF NOT EXISTS idx_assignment_classes_class_deleted ON assignment_classes (class_id, deleted_at);
CREATE INDEX IF NOT EXISTS idx_teachers_user_deleted ON teachers (user_id, deleted_at);
