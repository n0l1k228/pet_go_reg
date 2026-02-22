package sj

type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Password string `json:"password"` // Храним хэш, а не чистый пароль!
}
