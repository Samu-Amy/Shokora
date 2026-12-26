package requests

import "github.com/google/uuid"

// - Auth -

type RegisterUserReq struct {
	UserDataReq
	EmailFieldReq
	DoublePasswordFieldReq
}

type LoginUserReq struct {
	EmailFieldReq
	PasswordFieldReq
}

type OAuthGoogleCallbackReq struct {
	State string `json:"state" validate:"required,valid-base64-rawurl-32"` // base64
	Code  string `json:"code" validate:"required,max=512,safe-chars"`      // 512 is just to avoid strings too long
}

// - Verification -

type OTPVerificationReq struct {
	VerificationId uuid.UUID `json:"verification_id" validate:"required"`
	OTP            string    `json:"otp" validate:"required,valid-otp"`
}

type SendVerificationReq struct {
	EmailFieldReq
}

type ResetPasswordReq struct {
	PlainResetSessionToken string `json:"plain_reset_session_token" validate:"required,valid-base64-rawurl-32"` // base64
	PasswordFieldReq
}

type UpdatePasswordReq struct {
	OldPassword             string `json:"old_password" validate:"required,min=12,max=72,no-edge-spaces,valid-password"`
	NewPassword             string `json:"new_password" validate:"required,min=12,max=72,no-edge-spaces,valid-password,no-common-password,nefield=OldPassword"`
	InvalidateOtherSessions bool   `json:"invalidate_other_sessions"`
}

// - Utils -

type DoublePasswordFieldReq struct {
	Password             string `json:"password" validate:"required,min=12,max=72,no-edge-spaces,valid-password,no-common-password"`
	PasswordConfirmation string `json:"password_confirmation" validate:"required,min=12,max=72,no-edge-spaces,valid-password,no-common-password,eqfield=Password"`
}
