package authservice

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/Samu-Amy/Shokora/internal/auth"
	"github.com/Samu-Amy/Shokora/internal/data/requests"
	dtos "github.com/Samu-Amy/Shokora/internal/data/types"
	domerrors "github.com/Samu-Amy/Shokora/internal/errors/dom"
	interrors "github.com/Samu-Amy/Shokora/internal/errors/int"
	rstoken "github.com/Samu-Amy/Shokora/internal/store/reset-session-tokens"
)

// ----- VERIFY EMAIL  -----

func (service *AuthService) VerifyEmailWithMagicLink(ctx context.Context, plainToken string) error {
	// TODO: usare FOR UPDATE nel get (per l'eliminazione)? usare transaction?

	err := service.txManager.WithTx(ctx, func(tx *sql.Tx) error {

		// Hash token
		hashedToken := auth.HashBase64Token(plainToken)

		// Verify and get data
		magicLinkTokenQueryData, err := service.vTokenRepo.GetValidMagicLinkDataForUpdate(ctx, tx, hashedToken, auth.EmailVerification)
		if err != nil {
			service.logger.Warnw("Error getting magic link Token", "error", err)
			return err
		}

		// Verify user
		err = service.userRepo.SetIsVerified(ctx, magicLinkTokenQueryData.UserId)
		if err != nil {
			service.logger.Warnw("Error setting User is_verified", "error", err)
			return err
		}

		// Delete token
		if err = service.vTokenRepo.Delete(ctx, tx, magicLinkTokenQueryData.VerificationId); err != nil { // If it fails to delete there are no problems
			service.logger.Warnw("failed deleting verification token", "error", err)
		}

		return nil
	})

	return domerrors.ParseIntError(err)
}

func (service *AuthService) VerifyEmailWithOTP(ctx context.Context, payload *requests.OTPVerificationReq) error {

	err := service.txManager.WithTx(ctx, func(tx *sql.Tx) error {

		// Hash OTP
		hashedOTP := service.tokenAuthenticator.HashOTP(strings.TrimSpace(payload.OTP), auth.EmailVerification)

		// Verify and get data
		userId, err := service.verifyOtp(ctx, tx, payload.VerificationId, hashedOTP, service.config.Auth.OTP.MaxAttempts, auth.EmailVerification)
		if err != nil {
			service.logger.Warnw("Error verifying Otp", "error", err)
			return err
		}

		// Verify user
		err = service.userRepo.SetIsVerified(ctx, userId)
		if err != nil {
			service.logger.Warnw("Error setting User is_verified", "error", err)
			return err
		}

		// Delete token
		if err = service.vTokenRepo.Delete(ctx, tx, payload.VerificationId); err != nil { // If it fails to delete there are no problems
			service.logger.Warnw("failed deleting verification token", "error", err)
		}

		return nil
	})

	return domerrors.ParseIntError(err)
}

// ----- PASSWORD RESET  -----

// - Verification -

func (service *AuthService) VerifyPasswordResetWithMagicLink(ctx context.Context, plainToken string) (string, error) {

	var resetSessionToken string

	err := service.txManager.WithTx(ctx, func(tx *sql.Tx) error {

		// Hash token
		hashedToken := auth.HashBase64Token(plainToken)

		// Verify and get data
		magicLinkTokenQueryData, err := service.vTokenRepo.GetValidMagicLinkDataForUpdate(ctx, tx, hashedToken, auth.PasswordReset)
		if err != nil {
			service.logger.Warnw("Error getting magic link Token", "error", err)
			return err
		}

		// Generate reset session token
		plainResetSessionToken, err := auth.GenerateBase64Token(service.config.Auth.Token.ResetSessionTokenByteSize)
		if err != nil {
			return err
		}

		// Hash token and create token struct
		rsToken := rstoken.RSToken{
			UserId:    magicLinkTokenQueryData.UserId,
			TokenHash: auth.HashBase64Token(plainResetSessionToken),
			ExpiresAt: time.Now().Add(service.config.Token.ResetSessionTokenExp).UTC(),
		}

		// Create token in db
		err = service.rsTokenRepo.Create(ctx, tx, &rsToken)
		if err != nil {
			return err
		}

		// Delete token
		if err = service.vTokenRepo.Delete(ctx, tx, magicLinkTokenQueryData.VerificationId); err != nil { // If it fails to delete there are no problems
			service.logger.Warnw("failed deleting verification token", "error", err)
		}

		return nil
	})

	if err != nil {
		return "", domerrors.ParseIntError(err)
	}

	return resetSessionToken, nil
}

func (service *AuthService) VerifyPasswordResetWithOTP(ctx context.Context, payload *requests.OTPVerificationReq) (string, error) {

	var resetSessionToken string

	err := service.txManager.WithTx(ctx, func(tx *sql.Tx) error {

		// Hash OTP
		hashedOTP := service.tokenAuthenticator.HashOTP(strings.TrimSpace(payload.OTP), auth.PasswordReset)

		// Verify and get data
		userId, err := service.verifyOtp(ctx, tx, payload.VerificationId, hashedOTP, service.config.Auth.OTP.MaxAttempts, auth.PasswordReset)
		if err != nil {
			service.logger.Warnw("Error verifying Otp", "error", err)
			return err
		}

		// Generate reset session token
		plainResetSessionToken, err := auth.GenerateBase64Token(service.config.Auth.Token.ResetSessionTokenByteSize)
		if err != nil {
			return err
		}

		// Hash token and create token struct
		rsToken := rstoken.RSToken{
			UserId:    userId,
			TokenHash: auth.HashBase64Token(plainResetSessionToken),
			ExpiresAt: time.Now().Add(service.config.Token.ResetSessionTokenExp).UTC(),
		}

		// Create token in db
		err = service.rsTokenRepo.Create(ctx, tx, &rsToken)
		if err != nil {
			return err
		}

		// Delete token
		if err = service.vTokenRepo.Delete(ctx, tx, payload.VerificationId); err != nil { // If it fails to delete there are no problems
			service.logger.Warnw("failed deleting verification token", "error", err)
		}

		return nil
	})

	if err != nil {
		return "", domerrors.ParseIntError(err)
	}

	return resetSessionToken, nil
}

// - Reset -
func (service *AuthService) ResetPassword(ctx context.Context, payload *requests.ResetPasswordReq) error {

	err := service.txManager.WithTx(ctx, func(tx *sql.Tx) error {

		// Hash token
		hashedToken := auth.HashBase64Token(strings.TrimSpace(payload.PlainResetSessionToken))

		// Get token data from db
		resetSessionToken, err := service.rsTokenRepo.Get(ctx, hashedToken)
		if err != nil {
			return err
		}

		// Validate token
		if resetSessionToken.ExpiresAt.Before(time.Now().UTC()) {
			return interrors.IErrExpired
		}

		// Hash password
		hashedPassword, err := service.HashPassword(strings.TrimSpace(payload.Password))
		if err != nil {
			return err
		}

		// Update password
		err = service.userRepo.UpdatePassword(ctx, tx, resetSessionToken.UserId, hashedPassword)
		if err != nil {
			return err
		}

		// Delete token
		err = service.rsTokenRepo.Delete(ctx, tx, hashedToken)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return domerrors.ParseIntError(err)
	}

	return nil
}

// ----- TWO FACTOR AUTH  -----

func (service *AuthService) TwoFactorAuthWithOTP(ctx context.Context, payload *requests.OTPVerificationReq) (*dtos.AuthTokensDto, error) {

	var authTokensDto *dtos.AuthTokensDto
	var err error

	err = service.txManager.WithTx(ctx, func(tx *sql.Tx) error {

		// Hash OTP
		hashedOTP := service.tokenAuthenticator.HashOTP(strings.TrimSpace(payload.OTP), auth.TwoFactorAuth)

		// Verify and get data
		userId, err := service.verifyOtp(ctx, tx, payload.VerificationId, hashedOTP, service.config.Auth.OTP.MaxAttempts, auth.TwoFactorAuth)
		if err != nil {
			service.logger.Warnw("Error verifying Otp", "error", err)
			return err
		}

		// Delete old sessions
		_ = service.userSessionRepo.DeleteExpired(ctx, userId)

		// Create Auth Tokens
		authTokensDto, err = service.createNewAuthTokens(ctx, userId)
		if err != nil {
			return err
		}

		// Delete token
		if err = service.vTokenRepo.Delete(ctx, tx, payload.VerificationId); err != nil { // If it fails to delete there are no problems
			service.logger.Warnw("failed deleting verification token", "error", err)
		}

		return nil
	})

	if err != nil {
		return nil, domerrors.ParseIntError(err)
	}

	return authTokensDto, nil
}

// ----- RESEND VERIFICATION -----

func (service *AuthService) SendVerification(ctx context.Context, verificationType auth.VerificationType, email string) error {

	err := service.txManager.WithTx(ctx, func(tx *sql.Tx) error {

		// Get user from email
		userData, err := service.userRepo.GetUserVerificationDataByEmailForUpdate(ctx, tx, email)
		if err != nil {
			service.logger.Warnw("Error getting user verifica data in send verification", "verificationType", verificationType, "error", err)
			return err
		}

		// Create verification tokens
		verificationTokens, err := service.createVerificationTokensWithRetries(ctx, userData.Id, verificationType)
		if err != nil {
			return err
		}

		// Send email
		err = service.sendVerificationEmail(
			ctx,
			verificationType,
			userData.FirstName,
			email,
			verificationTokens.PlainMagicLinkToken,
			verificationTokens.PlainOTP,
		)
		if err != nil {
			service.logger.Warnw("Error sending verification email", "verificationType", verificationType, "error", err)
			return err
		}

		return nil
	})

	return domerrors.ParseIntError(err)
}
