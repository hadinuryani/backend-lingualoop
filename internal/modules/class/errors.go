package class

import "errors"

var (
	ErrClassNotFound   = errors.New("data kelas tidak ditemukan")
	ErrClassNameExists = errors.New("nama kelas sudah terdaftar pada tahun akademik ini")
	ErrSystemFail      = errors.New("terjadi kesalahan pada sistem, silakan coba lagi")
	ErrInvalidLevel           = errors.New("tingkatan kelas tidak valid")
	ErrMajorRequired          = errors.New("jurusan wajib diisi")
	ErrUnauthorizedAccess     = errors.New("anda tidak memiliki akses ke kelas ini")
	ErrStudentNotFound        = errors.New("data siswa tidak ditemukan")
	ErrTeacherSubjectConflict = errors.New("mata pelajaran ini sudah memiliki guru pengampu di kelas tersebut")
)
