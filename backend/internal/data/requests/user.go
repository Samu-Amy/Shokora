package requests

type UserDataReq struct {
	FirstName string `json:"first_name" validate:"required,min=1,max=50,valid-name"`
	LastName  string `json:"last_name" validate:"omitempty,max=50,valid-name"`
	Birthday  string `json:"birthday,omitempty" validate:"omitempty,valid-birthday"`
	// ImageUrl  string    `json:"image_url,omitempty" validate:"omitempty,url,safe-chars"` // usare url (se l'url sarà conforme al controllo)?
}

// - Utils -

type EmailFieldReq struct {
	Email string `json:"email" validate:"required,email,max=254,safe-chars"` // Length accepted by IETF
}

type PasswordFieldReq struct {
	Password string `json:"password" validate:"required,min=12,max=72,no-edge-spaces,valid-password,no-common-password"` // bcrypt clamp to 72 chars
}
