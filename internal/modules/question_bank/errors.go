package question_bank

import "errors"

var (
	ErrTopicNotFound      = errors.New("topik bank soal tidak ditemukan")
	ErrTopicAlreadyExists = errors.New("topik dengan nama tersebut sudah ada")
	ErrTopicInUse         = errors.New("topik tidak dapat dihapus karena masih digunakan oleh butir soal")
	ErrQuestionNotFound   = errors.New("butir soal bank soal tidak ditemukan")
	ErrUnauthorizedAccess = errors.New("anda tidak memiliki akses ke data bank soal ini")
	ErrInvalidQuestionType = errors.New("tipe soal tidak valid (harus pilihan_ganda atau essay)")
	ErrInvalidQuestionData = errors.New("data butir soal tidak lengkap atau tidak valid")
)
