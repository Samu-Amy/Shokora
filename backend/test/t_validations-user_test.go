package main

import (
	"testing"

	"github.com/Samu-Amy/Shokora/internal/data/requests"
)

// TODO: controlla dati errore (field e tag, magari fare una lista di struct con field(s) values and name e tag dell'errore)

// User Data Req
func TestUserDataReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			req := requests.UserDataReq{
				FirstName: randomFrom(validFirstNames),
				LastName:  randomFrom(validLastNames),
				Birthday:  randomFrom(validBirthdays),
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should allow empty optional fields", func(t *testing.T) {
		req := requests.UserDataReq{
			FirstName: "Mario",
			LastName:  "",
			Birthday:  "",
		}

		err := dataValidator.Struct(req)

		if err != nil {
			t.Errorf("expected valid, got %v", err)
		}
	})

	t.Run("should not pass first_name validation", func(t *testing.T) {
		invalidField := "first_name"
		logErr := false

		for val, expectedTag := range notValidFirstNamesValidation {
			req := requests.UserDataReq{
				FirstName: val,
				LastName:  randomFrom(validLastNames),
				Birthday:  randomFrom(validBirthdays),
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %q, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass last_name validation", func(t *testing.T) {
		invalidField := "last_name"
		logErr := false

		for val, expectedTag := range notValidLastNamesValidation {
			req := requests.UserDataReq{
				FirstName: randomFrom(validFirstNames),
				LastName:  val,
				Birthday:  randomFrom(validBirthdays),
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %q, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass birthday validation", func(t *testing.T) {
		invalidField := "birthday"
		expectedTag := "valid-birthday"
		logErr := false

		for _, val := range notValidBirthdays {
			req := requests.UserDataReq{
				FirstName: randomFrom(validFirstNames),
				LastName:  randomFrom(validLastNames),
				Birthday:  val,
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %q, error: %v", val, err)
			}
		}
	})

	t.Run("should not pass validation for more than one field", func(t *testing.T) {
		logErr := false

		req := requests.UserDataReq{
			FirstName: "-Jènt&",
			LastName:  "ben#",
			Birthday:  "124-08",
		}

		err := dataValidator.Struct(req)

		if err == nil {
			t.Error("expected not valid, got valid")
		}

		if logErr {
			t.Logf("error: %v", err)
		}

		validationErrors := parseValidationErr(t, err)

		// Check validation
		foundFirstNameErr := false
		foundLastNameErr := false
		foundBirthdayErr := false

		for _, ve := range validationErrors {
			switch {
			case ve.Field() == "first_name" && ve.Tag() == "valid-name":
				foundFirstNameErr = true
			case ve.Field() == "last_name" && ve.Tag() == "valid-name":
				foundLastNameErr = true
			case ve.Field() == "birthday" && ve.Tag() == "valid-birthday":
				foundBirthdayErr = true
			}
		}

		if !(foundFirstNameErr && foundLastNameErr && foundBirthdayErr) {
			t.Error("expected error on all fields")
		}
	})
}

// Email Field Req
func TestEmailFieldReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			req := requests.EmailFieldReq{
				Email: randomFrom(validEmails),
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass validation", func(t *testing.T) {
		invalidField := "email"
		logErr := false

		for val, expectedTag := range notValidEmailsValidation {
			req := requests.EmailFieldReq{
				Email: val,
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %q, error: %v", val, err)
			}
		}
	})
}

// Password Field Req

func TestPasswordFieldReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			req := requests.PasswordFieldReq{
				Password: randomFrom(validPasswords),
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass validation", func(t *testing.T) {
		invalidField := "password"
		logErr := false

		for val, expectedTag := range notValidPasswordsValidation {
			req := requests.PasswordFieldReq{
				Password: val,
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %q, error: %v", val, err)
			}
		}
	})
}

// Double Password Field Req

func TestDoublePasswordFieldReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			passw := randomFrom(validPasswords)

			req := requests.DoublePasswordFieldReq{
				Password:             passw,
				PasswordConfirmation: passw,
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass validation because of different password", func(t *testing.T) {
		invalidField := "password_confirmation"
		expectedTag := "eqfield"
		expectedParam := "Password"
		logErr := false

		for range validationTestsNum {
			passw1 := randomFrom(validPasswords)
			passw2 := randomFrom(validPasswords)

			for passw1 == passw2 {
				passw2 = randomFrom(validPasswords)
			}

			req := requests.DoublePasswordFieldReq{
				Password:             passw1,
				PasswordConfirmation: passw2,
			}

			err := dataValidator.Struct(req)

			assertValidationFailsWithParam(t, err, invalidField, expectedTag, expectedParam, "")

			if logErr {
				t.Logf("error: %v", err)
			}
		}
	})

	t.Run("should not pass validation because of invalid password", func(t *testing.T) {
		invalidField := "password"
		logErr := false

		for val, expectedTag := range notValidPasswordsValidation {
			req := requests.DoublePasswordFieldReq{
				Password:             val,
				PasswordConfirmation: val,
			}

			err := dataValidator.Struct(req)

			assertValidationFails(t, err, invalidField, expectedTag, val)

			if logErr {
				t.Logf("val: %q, error: %v", val, err)
			}
		}
	})
}

// Update Password Field Req

func TestUpdatePasswordReqValidation(t *testing.T) {
	t.Run("should pass validation", func(t *testing.T) {
		for range validationTestsNum {
			req := requests.UpdatePasswordReq{
				OldPassword:             randomFrom(validPasswords),
				NewPassword:             randomFrom(validPasswords),
				InvalidateOtherSessions: randomBool(),
			}

			err := dataValidator.Struct(req)

			if err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		}
	})

	t.Run("should not pass validation bacause of same password", func(t *testing.T) {
		invalidField := "new_password"
		expectedTag := "nefield"
		expectedParam := "OldPassword"
		logErr := false

		for range validationTestsNum {
			passw := randomFrom(validPasswords)

			req := requests.UpdatePasswordReq{
				OldPassword:             passw,
				NewPassword:             passw,
				InvalidateOtherSessions: randomBool(),
			}

			err := dataValidator.Struct(req)

			assertValidationFailsWithParam(t, err, invalidField, expectedTag, expectedParam, "")

			if logErr {
				t.Logf("error: %v", err)
			}
		}
	})

	t.Run("should not pass validation because of invalid password", func(t *testing.T) {
		invalidField1 := "old_password"
		invalidField2 := "new_password"
		logErr := false

		for val1, expectedTag1 := range notValidPasswordsValidation {
			for val2, expectedTag2 := range notValidPasswordsValidation {
				req := requests.UpdatePasswordReq{
					OldPassword:             val1,
					NewPassword:             val2,
					InvalidateOtherSessions: randomBool(),
				}

				err := dataValidator.Struct(req)

				if err == nil {
					t.Fatal("expected not valid, got valid")
				}

				if logErr {
					t.Logf("values: %s, %s, error: %v", val1, val2, err)
				}

				validationErrors := parseValidationErr(t, err)

				// Check validation
				foundOldPassword := false
				foundNewPassword := false

				for _, ve := range validationErrors {
					if ve.Field() == invalidField1 && ve.Tag() == expectedTag1 {
						foundOldPassword = true
					} else if ve.Field() == invalidField2 && ve.Tag() == expectedTag2 {
						foundNewPassword = true
					}
				}

				if !foundOldPassword && expectedTag1 != "no-common-password" { // Fix for updated OldPassword (no more check on common password)
					t.Errorf("expected error on field %q with tag %q not found, val: %q", invalidField1, expectedTag1, val1)
				} else if !foundNewPassword {
					t.Errorf("expected error on field %q with tag %q not found, val: %q", invalidField2, expectedTag2, val2)
				}
			}
		}
	})
}
