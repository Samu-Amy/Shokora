package dtos

import "time"

/*
The data required to set cookies for auth.
Should not be send this to frontend (is not serializable)
*/
type AuthTokensDto struct {
	AccessToken           string    `json:"-"`
	PlainRefreshToken     string    `json:"-"`
	AccessTokenExpiresAt  time.Time `json:"-"`
	RefreshTokenExpiresAt time.Time `json:"-"`
}

/*
Contains AuthTokensDto plus data for the middleware
*/
type AuthTokensCheckDto struct {
	// IsAccessTokenValid bool
	UserId        int64
	SessionId     int64
	AuthTokensDto AuthTokensDto
}
