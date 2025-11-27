package model



type AuthResponse struct {
	Token string `json:"token"`
}

type Credentials struct {
	Name string `json:"name"`
	Password string `json:"password"`
}




