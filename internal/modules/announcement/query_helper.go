package announcement

import (
	"strings"
)

const (
	commentSelectColumns = `
		c.id, c.announcement_id, c.author_user_id, COALESCE(t.full_name, s.full_name, u.full_name) AS author_name, u.role, COALESCE(t.photo, s.photo, '') AS author_photo,
		c.parent_id, c.content, c.created_at
	`

	announcementSelectColumns = `
		a.id, a.class_id, COALESCE(a.subject_id, '') AS subject_id, a.author_user_id, COALESCE(t.full_name, s.full_name, u.full_name) AS author_name, u.role, COALESCE(t.photo, s.photo, '') AS author_photo,
		a.content, a.is_pinned, a.created_at
	`
)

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
