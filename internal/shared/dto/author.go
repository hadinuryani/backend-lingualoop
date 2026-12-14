package dto

// AuthorDTO merepresentasikan informasi penulis pengumuman, tugas, atau materi dalam respons API.
type AuthorDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	Photo string `json:"photo,omitempty"`
}

// NewAuthorDTO memetakan ID, nama, role internal, dan foto menjadi AuthorDTO berlabel Indonesia.
func NewAuthorDTO(id, name, roleStr string, photo ...string) AuthorDTO {
	displayRole := roleStr
	switch roleStr {
	case "teacher":
		displayRole = "Guru Mata Pelajaran"
	case "student":
		displayRole = "Siswa"
	case "admin":
		displayRole = "Administrator"
	}
	photoStr := ""
	if len(photo) > 0 {
		photoStr = photo[0]
	}
	return AuthorDTO{
		ID:    id,
		Name:  name,
		Role:  displayRole,
		Photo: photoStr,
	}
}
