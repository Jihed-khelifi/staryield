package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// hashError maps a password-hashing failure. Back-pressure from the hasher
// (security.ErrBusy: no slot became free in time) is a retryable 503 that
// says nothing about the password; anything else is internal.
func hashError(err error) error {
	if errors.Is(err, security.ErrBusy) {
		return apperror.Unavailable(err)
	}
	return apperror.Internal(err)
}

// hasherBusy reports whether a verification failed only because the hasher
// was saturated (never a wrong password; not a failed attempt).
func hasherBusy(err error) bool { return errors.Is(err, security.ErrBusy) }

// reauthPassword re-checks the password of a signed-in user before a
// sensitive action (data export, changing payout details). An account created
// with Google has no password yet (password_not_set). A missing, oversized or
// wrong password is a 422 on the password field, and the work of one hash is
// always done so the answer's timing does not tell the cases apart.
func reauthPassword(ctx context.Context, users repository.UserRepository, hasher *security.PasswordHasher, userID uuid.UUID, password string) error {
	u, err := users.GetByID(ctx, userID)
	if err != nil {
		return mapRepoErr(err, "User")
	}
	if !u.HasPassword() { // created with Google: set a password first
		return apperror.PasswordNotSet()
	}
	if password == "" || len(password) > security.PasswordMaxLength*4 {
		if err := hasher.VerifyDummyContext(ctx, password); err != nil {
			return hashError(err)
		}
		return apperror.Validation(map[string]string{"password": "The password is incorrect."})
	}
	if _, err := hasher.VerifyContext(ctx, password, u.PasswordHash); err != nil {
		if hasherBusy(err) {
			return hashError(err)
		}
		return apperror.Validation(map[string]string{"password": "The password is incorrect."})
	}
	return nil
}
