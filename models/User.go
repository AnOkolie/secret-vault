package models

type Users struct{
	Id string `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	Password string `json:"password" db:"password"`
	Email string `json:"email" db:"email"`
	Created_at string `json:"created_at" db:"created_at"`
}