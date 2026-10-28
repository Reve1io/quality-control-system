package model

type User struct {
	ID           string
	Username     string
	PasswordHash string
	Role         string
	IsActive     bool
}

type LoginRequest struct {
	Login    string `json:"username"`
	Password string `json:"password"`
}

//curl.exe -X POST "http://127.0.0.1:8080/api/v1/login" -d '{"username": "admin", "password": "admin123"}'
