package announcement

import "backend-lingualoop/pkg/pagination"

type Pagination = pagination.Params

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
