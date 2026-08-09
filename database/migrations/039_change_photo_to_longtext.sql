-- ============================================================
-- Migration 039: Ubah tipe kolom photo menjadi LONGTEXT
-- Mendukung penyimpanan foto profil format Base64 (hingga 16MB) pada tabel teachers dan students
-- ============================================================

ALTER TABLE teachers MODIFY photo LONGTEXT;
ALTER TABLE students MODIFY photo LONGTEXT;
