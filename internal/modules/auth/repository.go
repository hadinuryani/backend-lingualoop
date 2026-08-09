package auth

import (
	"context"
	"database/sql"
	"errors"
)

type Repository interface {
	FindByIdentifier(ctx context.Context, identifier string) (*User, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{
		db: db,
	}
}

const selectUser = `
SELECT 
	u.id, 
	u.email, 
	u.username, 
	u.password_hash, 
	COALESCE(t.full_name, st.full_name, u.full_name) AS full_name, 
	u.role, 
	COALESCE(t.photo, st.photo, u.avatar_url) AS avatar_url, 
	u.is_active
FROM users u
LEFT JOIN teachers t ON t.user_id = u.id AND t.deleted_at IS NULL
LEFT JOIN students st ON st.user_id = u.id AND st.deleted_at IS NULL
`

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(scanner scanner) (*User, error) {
	var user User
	var avatarURL sql.NullString

	err := scanner.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.FullName,
		&user.Role,
		&avatarURL,
		&user.IsActive,
	)
	if err != nil {
		return nil, err
	}

	if avatarURL.Valid {
		user.AvatarURL = avatarURL.String
	}

	return &user, nil
}

// FindByIdentifier mencari user berdasarkan username atau alamat email
func (r *repository) FindByIdentifier(ctx context.Context, identifier string) (*User, error) {
	query := selectUser + ` WHERE (u.email = ? OR u.username = ?) AND u.deleted_at IS NULL LIMIT 1`

	user, err := scanUser(r.db.QueryRowContext(ctx, query, identifier, identifier))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User tidak ditemukan
		}
		return nil, err // Error lain dari database
	}

	return user, nil
}
