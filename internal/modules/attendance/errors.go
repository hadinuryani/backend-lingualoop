package attendance

import "errors"

var (
	ErrStudentNotFound      = errors.New("data siswa tidak ditemukan")
	ErrTeacherNotFound      = errors.New("data guru tidak ditemukan")
	ErrClassNotFound        = errors.New("kelas tidak ditemukan")
	ErrSessionNotFound      = errors.New("sesi absensi atau QR code tidak ditemukan")
	ErrSessionClosed        = errors.New("sesi absensi QR sudah ditutup atau tidak aktif")
	ErrStudentNotEnrolled   = errors.New("siswa tidak terdaftar pada kelas ini")
	ErrTeacherUnauthorized  = errors.New("anda tidak memiliki akses absensi untuk kelas ini")
	ErrLocationRequired     = errors.New("koordinat lokasi GPS wajib dikirim untuk validasi absensi")
	ErrOutOfLocationRange   = errors.New("lokasi anda berada di luar radius kelas yang diizinkan")
	ErrInvalidAttendanceCode = errors.New("status kehadiran harus H, I, S, atau A")
	ErrInvalidLeaveType     = errors.New("jenis pengajuan harus I (Izin) atau S (Sakit)")
	ErrInvalidDateRange     = errors.New("format tanggal mulai/selesai tidak valid")
	ErrLeaveReasonRequired  = errors.New("alasan izin/sakit wajib diisi")
	ErrLeaveRequestNotFound = errors.New("data pengajuan izin tidak ditemukan")
	ErrInvalidReviewStatus  = errors.New("status review harus APPROVED atau REJECTED")
	ErrNoActiveAcademicYear = errors.New("tidak ada tahun ajaran aktif")
)
