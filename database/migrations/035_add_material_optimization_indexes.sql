-- Migration 035: Add optimization indexes for materials and material_files queries
CREATE INDEX IF NOT EXISTS idx_material_files_material_deleted ON material_files (material_id, deleted_at);
CREATE INDEX IF NOT EXISTS idx_material_classes_class_deleted ON material_classes (class_id, deleted_at);
CREATE INDEX IF NOT EXISTS idx_materials_teacher_deleted ON materials (teacher_id, deleted_at);
