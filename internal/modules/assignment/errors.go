package assignment

import "errors"

var (
	ErrAssignmentNotFound          = errors.New("tugas/soal tidak ditemukan")
	ErrAssignmentForbidden         = errors.New("anda tidak memiliki hak akses untuk mengubah/menghapus tugas ini")
	ErrAssignmentCreateForbidden    = errors.New("hanya guru dan admin yang diperbolehkan membuat tugas/soal")
	ErrInvalidAssignmentTitle      = errors.New("judul tugas/soal tidak boleh kosong")
	ErrInvalidDeadline             = errors.New("format tanggal deadline tidak valid (contoh format: YYYY-MM-DD HH:MM:SS atau ISO 8601)")
	ErrInvalidPassingScore         = errors.New("nilai KKM (passing score) tidak boleh lebih besar dari nilai maksimum (max score)")
	ErrInvalidQuestionText         = errors.New("teks soal tidak boleh kosong")
	ErrInvalidQuestionType         = errors.New("tipe soal tidak valid")
	ErrInvalidQuestionOptions      = errors.New("soal pilihan ganda harus memiliki minimal 2 pilihan jawaban")
	ErrInvalidCorrectAnswer        = errors.New("kunci jawaban soal pilihan ganda harus sesuai dengan salah satu pilihan yang tersedia")
	ErrInvalidQuestionPoints       = errors.New("total poin butir soal harus sama dengan skor maksimum tugas")
	ErrUnauthorizedAccess        = errors.New("anda tidak memiliki akses ke kelas ini")
	ErrTeacherNotAssignedToClass = errors.New("guru tidak memiliki penugasan mata pelajaran di kelas ini pada tahun akademik aktif")
	ErrAcademicYearNotFound      = errors.New("tahun akademik aktif tidak ditemukan di sistem")
	ErrAcademicYearInvalid       = errors.New("semester pada tahun akademik aktif belum dikonfigurasi secara valid")
	ErrSubjectRequired           = errors.New("silakan pilih mata pelajaran secara spesifik karena anda mengajar lebih dari satu mata pelajaran di kelas ini")
	ErrCommentNotFound           = errors.New("komentar tidak ditemukan")
	ErrCommentForbidden          = errors.New("anda tidak memiliki izin untuk mengubah/menghapus komentar ini")
	ErrInvalidCommentContent     = errors.New("isi komentar tidak boleh kosong")
	ErrInvalidParentComment      = errors.New("komentar induk tidak valid")
	ErrInvalidStatus             = errors.New("status tugas tidak valid")
)
