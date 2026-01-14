package auth

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password "`
}

type LoginPesponse struct {
	Token   string `json:"token"`
	Message string `json:"message"`
}
