package notification

import "errors"

var (
	ErrStudentNotFound      = errors.New("data siswa tidak ditemukan")
	ErrNotificationNotFound = errors.New("notifikasi tidak ditemukan")
)
