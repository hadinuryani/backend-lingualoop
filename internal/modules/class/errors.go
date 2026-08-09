package class

import "errors"

var (
	ErrClassNotFound   = errors.New("data kelas tidak ditemukan")
	ErrClassNameExists = errors.New("nama kelas sudah terdaftar pada tahun akademik ini")
	ErrSystemFail      = errors.New("terjadi kesalahan pada sistem, silakan coba lagi")
	ErrInvalidLevel    = errors.New("tingkatan kelas tidak valid")
	ErrMajorRequired   = errors.New("jurusan wajib diisi")
	ErrTSCDuplicate           = errors.New("mata pelajaran ini sudah ditugaskan ke guru lain di kelas ini pada tahun akademik berjalan")
	ErrTSCNotFound            = errors.New("penugasan guru-mapel tidak ditemukan")
	ErrStudentAlreadyInClass = errors.New("siswa sudah terdaftar di kelas lain pada tahun akademik yang aktif saat ini")
	ErrStudentClassNotFound  = errors.New("data pendaftaran siswa di kelas tidak ditemukan")
)
