package student_portal

import (
	"context"
	"fmt"
	"strings"

	"backend-lingualoop/pkg/security"
)

func (s *service) GetProfile(ctx context.Context, userID string) (*StudentProfileDTO, error) {
	return s.repo.GetProfileByUserID(ctx, userID)
}

func (s *service) UpdateProfile(ctx context.Context, userID string, req UpdateStudentProfileRequest) (*StudentProfileDTO, error) {
	req.Phone = strings.TrimSpace(req.Phone)
	req.BirthPlace = strings.TrimSpace(req.BirthPlace)
	req.BirthDate = strings.TrimSpace(req.BirthDate)
	req.AddressRegion = strings.TrimSpace(req.AddressRegion)
	req.AddressDetail = strings.TrimSpace(req.AddressDetail)
	return s.repo.UpdateProfileByUserID(ctx, userID, req)
}

func (s *service) ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error {
	if strings.TrimSpace(req.CurrentPassword) == "" {
		return ErrCurrentPasswordReq
	}
	if len(req.NewPassword) < 8 {
		return ErrNewPasswordTooShort
	}
	if len(req.NewPassword) > security.MaxPasswordBytes {
		return ErrNewPasswordTooLong
	}
	if req.NewPassword != req.ConfirmPassword {
		return ErrPasswordMismatch
	}

	dbHash, err := s.repo.GetPasswordHashByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if !security.CheckPassword(req.CurrentPassword, dbHash) {
		return ErrInvalidCurrentPassword
	}
	if security.CheckPassword(req.NewPassword, dbHash) {
		return ErrNewPasswordSameAsOld
	}

	newHash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("gagal memproses kata sandi baru: %w", err)
	}
	return s.repo.ChangePassword(ctx, userID, newHash)
}
