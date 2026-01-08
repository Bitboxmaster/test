package auth

type LoginPesponse struct {
	Token string `json:"token"`
	Message string `json:"message"`
}
