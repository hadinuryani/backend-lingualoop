package pagination

// Params merepresentasikan parameter pagination yang telah dinormalisasi.
type Params struct {
	Page   int
	Limit  int
	Offset int
}

// Normalize menormalkan page & limit terhadap batas defaultLimit dan maxLimit.
func Normalize(page, limit, defaultLimit, maxLimit int) Params {
	if page < 1 {
		page = 1
	}
	if page > 10000 {
		page = 10000
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if maxLimit > 0 && limit > maxLimit {
		limit = maxLimit
	}
	return Params{
		Page:   page,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}
}

// TotalPages menghitung total halaman dari jumlah data dan ukuran limit per halaman.
func TotalPages(total, limit int) int {
	if total <= 0 || limit <= 0 {
		return 0
	}
	return (total + limit - 1) / limit
}
