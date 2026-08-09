package material

import "errors"

var (
	ErrMaterialNotFound          = errors.New("materi pelajaran tidak ditemukan")
	ErrMaterialForbidden         = errors.New("anda tidak memiliki hak akses untuk mengubah/menghapus materi ini")
	ErrMaterialCreateForbidden    = errors.New("hanya guru dan admin yang diperbolehkan menambahkan materi pelajaran")
	ErrInvalidMaterialTitle      = errors.New("judul materi pelajaran tidak boleh kosong")
	ErrInvalidFileSize           = errors.New("ukuran file tidak valid")
	ErrDefaultTopicProtected      = errors.New("topik default 'Tidak ada topik' tidak dapat diubah atau dihapus")
	ErrTopicNotFound             = errors.New("topik materi tidak ditemukan di kelas ini")
	ErrTopicAlreadyExists        = errors.New("topik dengan nama tersebut sudah ada di kelas ini")
	ErrInvalidTopicName          = errors.New("nama topik tidak boleh kosong")
	ErrUnauthorizedAccess        = errors.New("anda tidak memiliki akses ke kelas ini")
	ErrTeacherNotAssignedToClass = errors.New("guru tidak memiliki penugasan mata pelajaran di kelas ini pada tahun akademik aktif")
	ErrAcademicYearNotFound      = errors.New("tahun akademik aktif tidak ditemukan di sistem")
	ErrAcademicYearInvalid       = errors.New("semester pada tahun akademik aktif belum dikonfigurasi secara valid")
)
