package teacher_portal

import "errors"

var (
	ErrTeacherNotFound        = errors.New("guru tidak ditemukan untuk user ini")
	ErrNoActiveAcademicYear   = errors.New("tidak ada tahun ajaran aktif")
	ErrFullNameRequired       = errors.New("nama lengkap tidak boleh kosong")
	ErrFullNameTooShort       = errors.New("nama lengkap minimal 3 karakter")
	ErrCurrentPasswordReq     = errors.New("kata sandi saat ini wajib diisi")
	ErrNewPasswordTooShort    = errors.New("kata sandi baru minimal 8 karakter")
	ErrNewPasswordTooLong     = errors.New("kata sandi baru tidak boleh lebih dari 72 bytes")
	ErrPasswordMismatch       = errors.New("konfirmasi kata sandi tidak cocok")
	ErrInvalidCurrentPassword = errors.New("kata sandi saat ini salah")
	ErrNewPasswordSameAsOld   = errors.New("kata sandi baru tidak boleh sama dengan kata sandi saat ini")
)
