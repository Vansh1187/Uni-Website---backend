package models

type User struct {
	ID    int    `json:"id"`       
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Gender string `json:"gender" binding:"required"`
	Role string `json:"role" binding:"required"`
	OTP  string `json:"-"`
}

type Admin struct {
	ID     int    `json:"id"`
	Name   string `json:"name" binding:"required"`
	Email  string `json:"email" binding:"required,email"`
	Gender string `json:"gender" binding:"required"`
	Role   string `json:"role" binding:"required"`
}