package main

import (
	"testing"

	"github.com/Samu-Amy/Shokora/internal/data/requests"
	"github.com/google/uuid"
)

// TODO: fix (controlla sia test che mock data)

// Google OAuth Callback Req
func TestOAuthGoogleCallbackReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			req := requests.OAuthGoogleCallbackReq{
				State: randomFrom(validBase64RawUrl32BytesString),
				Code:  randomFrom(validGoogleCodes),
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass state validation", func(t *testing.T) {
		invalidField := "state"
		logErr := false

		for val, expectedTag := range notValidBase64RawUrl32BytesString {
			req := requests.OAuthGoogleCallbackReq{
				State: val,
				Code:  randomFrom(validGoogleCodes),
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %s, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass code validation", func(t *testing.T) {
		invalidField := "code"
		logErr := false

		for val, expectedTag := range notValidGoogleCodesValidation {
			req := requests.OAuthGoogleCallbackReq{
				State: randomFrom(validBase64RawUrl32BytesString),
				Code:  val,
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %s, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass validation for both fields", func(t *testing.T) {
		logErr := false

		for val1, expectedTag1 := range notValidBase64RawUrl32BytesString {
			for val2, expectedTag2 := range notValidGoogleCodesValidation {

				req := requests.OAuthGoogleCallbackReq{
					State: val1,
					Code:  val2,
				}

				err := dataValidator.Struct(req)

				if err == nil {
					t.Error("expected not valid, got valid")
				}

				if logErr {
					t.Logf("error: %v", err)
				}

				validationErrors := parseValidationErr(t, err)

				foundStateErr := false
				foundCodeErr := false

				for _, ve := range validationErrors {
					switch {
					case ve.Field() == "state" && ve.Tag() == expectedTag1:
						foundStateErr = true
					case ve.Field() == "code" && ve.Tag() == expectedTag2:
						foundCodeErr = true
					}
				}

				if !(foundStateErr && foundCodeErr) {
					t.Error("expected error on both state and code fields")
				}
			}
		}

	})
}

// OTP Verification Req
func TestOTPVerificationReqValidation(t *testing.T) {
	validUUID := uuid.New()

	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			req := requests.OTPVerificationReq{
				VerificationId: validUUID,
				OTP:            randomFrom(validOTPs),
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass verification_id validation for nil UUID", func(t *testing.T) {
		invalidField := "verification_id"
		expectedTag := "required"
		logErr := false

		req := requests.OTPVerificationReq{
			VerificationId: uuid.Nil,
			OTP:            randomFrom(validOTPs),
		}

		err := dataValidator.Struct(req)

		assertValidationFails(t, err, invalidField, expectedTag, "")

		if logErr {
			t.Logf("val: %s, error: %v", "", err)
		}
	})

	t.Run("should not pass OTP validation", func(t *testing.T) {
		invalidField := "otp"
		logErr := false

		for val, expectedTag := range notValidOTPsValidation {
			req := requests.OTPVerificationReq{
				VerificationId: validUUID,
				OTP:            val,
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %s, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass validation for both fields", func(t *testing.T) {
		invalidField1 := "verification_id"
		invalidField2 := "otp"
		logErr := false

		for val, expectedTag := range notValidOTPsValidation {
			req := requests.OTPVerificationReq{
				VerificationId: uuid.Nil,
				OTP:            val,
			}

			err := dataValidator.Struct(req)

			if err == nil {
				t.Error("expected not valid, got valid")
			}

			if logErr {
				t.Logf("error: %v", err)
			}

			validationErrors := parseValidationErr(t, err)

			foundVerificationIDErr := false
			foundOTPErr := false

			for _, ve := range validationErrors {
				if ve.Field() == invalidField1 && ve.Tag() == "required" {
					foundVerificationIDErr = true
				} else if ve.Field() == invalidField2 && ve.Tag() == expectedTag {
					foundOTPErr = true
				}
			}

			if !(foundVerificationIDErr && foundOTPErr) {
				t.Error("expected error on both verification_id and otp fields")
			}
		}
	})
}

// Reset Password Req
func TestResetPasswordReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			req := requests.ResetPasswordReq{
				PlainResetSessionToken: randomFrom(validBase64RawUrl32BytesString),
				PasswordFieldReq: requests.PasswordFieldReq{
					Password: randomFrom(validPasswords),
				},
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass plain_reset_session_token validation", func(t *testing.T) {
		invalidField := "plain_reset_session_token"
		logErr := false

		for val, expectedTag := range notValidBase64RawUrl32BytesString {

			req := requests.ResetPasswordReq{
				PlainResetSessionToken: val,
				PasswordFieldReq: requests.PasswordFieldReq{
					Password: randomFrom(validPasswords),
				},
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %s, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass password validation", func(t *testing.T) {
		invalidField := "password"
		logErr := false

		for val, expectedTag := range notValidPasswordsValidation {

			req := requests.ResetPasswordReq{
				PlainResetSessionToken: randomFrom(validBase64RawUrl32BytesString),
				PasswordFieldReq: requests.PasswordFieldReq{
					Password: val,
				},
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %s, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass validation for both fields", func(t *testing.T) {
		logErr := false

		for val1, expectedTag1 := range notValidBase64RawUrl32BytesString {
			for val2, expectedTag2 := range notValidPasswordsValidation {

				req := requests.ResetPasswordReq{
					PlainResetSessionToken: val1,
					PasswordFieldReq: requests.PasswordFieldReq{
						Password: val2,
					},
				}

				err := dataValidator.Struct(req)

				if err == nil {
					t.Error("expected not valid, got valid")
				}

				if logErr {
					t.Logf("error: %v", err)
				}

				validationErrors := parseValidationErr(t, err)

				foundTokenErr := false
				foundPasswordErr := false

				for _, ve := range validationErrors {
					switch {
					case ve.Field() == "plain_reset_session_token" && ve.Tag() == expectedTag1:
						foundTokenErr = true
					case ve.Field() == "password" && ve.Tag() == expectedTag2:
						foundPasswordErr = true
					}
				}

				if !(foundTokenErr && foundPasswordErr) {
					t.Error("expected error on both plain_reset_session_token and password fields")
				}
			}
		}

	})
}

// Send Verification Req
func TestSendVerificationReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for _, val := range validEmails {
			req := requests.SendVerificationReq{
				EmailFieldReq: requests.EmailFieldReq{
					Email: val,
				},
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass email validation", func(t *testing.T) {
		invalidField := "email"
		logErr := false

		for val, expectedTag := range notValidEmailsValidation {
			req := requests.SendVerificationReq{
				EmailFieldReq: requests.EmailFieldReq{
					Email: val,
				},
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %s, error: %v", val, err)
			}
		}
	})
}
