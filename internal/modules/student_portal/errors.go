package student_portal

import "errors"

var (
	ErrStudentNotFound        = errors.New("siswa tidak ditemukan untuk akun ini")
	ErrNoActiveAcademicYear   = errors.New("tidak ada tahun ajaran aktif")
	ErrClassNotEnrolled       = errors.New("siswa tidak terdaftar pada kelas tersebut")
	ErrCurrentPasswordReq     = errors.New("kata sandi saat ini wajib diisi")
	ErrNewPasswordTooShort    = errors.New("kata sandi baru minimal 8 karakter")
	ErrNewPasswordTooLong     = errors.New("kata sandi baru tidak boleh lebih dari 72 bytes")
	ErrPasswordMismatch       = errors.New("konfirmasi kata sandi tidak cocok")
	ErrInvalidCurrentPassword = errors.New("kata sandi saat ini salah")
	ErrNewPasswordSameAsOld   = errors.New("kata sandi baru tidak boleh sama dengan kata sandi saat ini")
)
