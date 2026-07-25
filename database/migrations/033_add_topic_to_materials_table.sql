-- ============================================================
-- Migration 033: Tambahkan kolom topic pada tabel materials
-- Untuk pengelompokan materi pelajaran berdasarkan topik
-- ============================================================

ALTER TABLE materials 
ADD COLUMN topic VARCHAR(255) NOT NULL DEFAULT 'Tidak ada topik' AFTER title;

CREATE INDEX idx_materials_topic ON materials(topic);
