-- Migration 035: Add optimization indexes for materials and material_classes queries
CREATE INDEX idx_material_classes_class_deleted ON material_classes (class_id, deleted_at);
CREATE INDEX idx_materials_teacher_deleted ON materials (teacher_id, deleted_at);
