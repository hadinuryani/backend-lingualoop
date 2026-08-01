package announcement

import "errors"

var (
	ErrAnnouncementNotFound       = errors.New("pengumuman tidak ditemukan")
	ErrAnnouncementForbidden      = errors.New("anda tidak memiliki hak akses untuk mengubah/menghapus pengumuman ini")
	ErrAnnouncementCreateForbidden = errors.New("hanya guru dan admin yang diperbolehkan membuat pengumuman")
	ErrInvalidAnnouncementContent = errors.New("isi pengumuman atau polling wajib diisi")
	
	ErrCommentNotFound            = errors.New("komentar tidak ditemukan")
	ErrCommentForbidden           = errors.New("anda tidak memiliki hak akses untuk menghapus komentar ini")
	ErrInvalidParentComment       = errors.New("balasan komentar tidak valid atau berasal dari pengumuman yang berbeda")
	
	ErrPollNotFound               = errors.New("polling tidak ditemukan")
	ErrOptionNotFound             = errors.New("opsi polling tidak ditemukan")
	ErrPollHasVotes               = errors.New("polling yang sudah memiliki suara voting tidak dapat diubah atau dihapus")
	
	ErrUnauthorizedAccess         = errors.New("anda tidak memiliki akses ke kelas ini")
)
