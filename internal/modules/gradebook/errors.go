package gradebook

import "errors"

var (
	ErrGradebookClassNotFound   = errors.New("kelas tidak ditemukan di sistem")
	ErrSubmissionNotFound      = errors.New("data pengerjaan tugas tidak ditemukan")
	ErrAssignmentClosed        = errors.New("tugas ini telah ditutup dan tidak dapat menerima pengiriman jawaban baru")
	ErrAssignmentNotPublished   = errors.New("tugas ini belum dipublikasikan")
	ErrUnauthorizedAccess      = errors.New("anda tidak memiliki akses ke kelas ini")
	ErrGradeForbidden          = errors.New("hanya guru dan admin yang diperbolehkan menilai pengerjaan tugas")
	ErrInvalidGradeScore       = errors.New("nilai yang diberikan tidak boleh melebihi skor maksimum tugas atau kurang dari 0")
	ErrInvalidQuestionScore    = errors.New("nilai per butir soal tidak boleh melebihi poin maksimal butir soal tersebut atau kurang dari 0")
	ErrInvalidQuestion         = errors.New("butir soal yang dijawab tidak terdaftar pada tugas ini")
	ErrPartialGradingNotAllowed  = errors.New("penilaian tugas harus mencakup seluruh butir soal yang ada")
	ErrDuplicateQuestionGrade  = errors.New("terdapat nilai ganda untuk butir soal yang sama")
	ErrAnswerNotFound          = errors.New("jawaban siswa untuk butir soal tersebut tidak ditemukan")
	ErrEmptySubmission         = errors.New("pengiriman jawaban tidak boleh kosong")
	ErrDuplicateAnswer         = errors.New("terdapat jawaban ganda untuk butir soal yang sama")
	ErrAlreadySubmitted        = errors.New("anda sudah mengirimkan jawaban untuk tugas ini")
	ErrAlreadyGraded           = errors.New("tugas ini sudah dinilai dan tidak dapat dikirimkan ulang")
)
