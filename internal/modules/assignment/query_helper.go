package assignment

import "strings"

type Pagination struct {
	Page   int
	Limit  int
	Offset int
}

func NormalizePagination(page, limit int) Pagination {
	if page < 1 {
		page = 1
	}
	if page > 10000 {
		page = 10000
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	offset := (page - 1) * limit
	return Pagination{
		Page:   page,
		Limit:  limit,
		Offset: offset,
	}
}

func buildInClause(ids []string) (string, []any) {
	if len(ids) == 0 {
		return "", []any{}
	}

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))

	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	return strings.Join(placeholders, ", "), args
}
