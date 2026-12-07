package database

import (
	"context"
	"database/sql"
	"errors"

	interrors "github.com/Samu-Amy/Shokora/internal/errors/int"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

// Error codes
const (
	UNIQUE_VIOLATION_ERROR = pqerror.Code("23505")
	CHECK_VIOLATION_ERROR  = pqerror.Code("23514")
	QUERY_CANCELED_ERROR   = pqerror.Code("57014")
)

// TODO: aggiungi errori foreign key (tipo "user_settings_user_id_fkey")

// Error constraints
const (
	// Verification tokens
	// vtokensUserIdAndVerificationTypeUnique = "v_tokens_user_id_and_verification_type_unique" // Unique (user_id, verification_id), usually handled by the create query

	// Duplicate Magic Link Token
	vtokensMagicLinkTokenUnique = "v_tokens_magic_link_token_hash_unique"

	// vtokensVerificationTypeRangeCheck      = "v_tokens_verification_type_range_check"        // Verification type enum out of range
	// vtokensOtpAttemptsRangeCheck           = "v_tokens_otp_attempts_range_check"             // Attempts ([0, 255]) out of range (smallint in uint8 range)
	// vtokensMagicLinkTokenCheck             = "v_tokens_magic_link_token_hash_check"          // Magic Link Token and expiration check (must be both null or not null)

	// Duplicate Refresh Token
	refreshTokensTokenUnique = "refresh_tokens_token_hash_unique" // Duplicate Refresh Token

	// Duplicate "repaces" Refresh Token id (reused token)
	refreshTokensReplacesUnique = "refresh_tokens_replaces_unique"

	// Users
	// usersUserEmailUnique    = "users_email_unique"          // Duplicate email
	// usersUserRoleRangeCheck = "users_user_role_range_check" // Role enum out of range

	// User Settings
	// userSettingsUserIdUnique = "user_settings_user_id_unique"

	// User Stats
	// userStatsUserIdUnique = "user_stats_user_id_unique"
	// userStatsPointsRangeCheck = "user_stats_points_range_check"
	// userStatsNumOfOrdersRangeCheck = "user_stats_num_of_orders_range_check"

	// Products
	// productsPriceRangeCheck    = "products_price_range_check"    // Price (>0) out of range
	// productsDiscountRangeCheck = "products_discount_range_check" // Discount ([0, 1]) out of range
)

// Check postgres error constraint
func isPostgresErrorCode(err error, errorCode pq.ErrorCode) bool {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		return pgErr.Code == errorCode
	}
	return false
}

func isPostgresError(err error, errorCode pq.ErrorCode, constraint string) bool {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		return pgErr.Code == errorCode && pgErr.Constraint == constraint
	}
	return false
}

// Parse db errors into custom interrors when necessary or return the err
func ParseDbError(err error) error {
	switch {
	// Generic
	case errors.Is(err, sql.ErrNoRows):
		return interrors.IErrNotFound

	case errors.Is(err, context.DeadlineExceeded), isPostgresErrorCode(err, QUERY_CANCELED_ERROR):
		return interrors.IErrTimeout

	// Verification
	case isPostgresError(err, UNIQUE_VIOLATION_ERROR, vtokensMagicLinkTokenUnique), isPostgresError(err, UNIQUE_VIOLATION_ERROR, refreshTokensTokenUnique):
		return interrors.IErrDuplicateToken

	// Auth
	case isPostgresError(err, UNIQUE_VIOLATION_ERROR, refreshTokensReplacesUnique):
		return interrors.IErrReusedToken

	// Defaults
	case isPostgresErrorCode(err, CHECK_VIOLATION_ERROR):
		return interrors.IErrInvalid

	case isPostgresErrorCode(err, UNIQUE_VIOLATION_ERROR):
		return interrors.IErrDuplicate

	default:
		return err
	}
}

// Wrap ExecContext to obtain the parsed error
func HandleExecContextResult(res sql.Result, err error) error {
	// ExecContext error
	if err != nil {
		return ParseDbError(err)
	}

	// Check rows
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return interrors.IErrNoRowsAffected
	}

	return nil
}
