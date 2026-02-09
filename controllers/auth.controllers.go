package controllers

import (
	"database/sql"
	"net/http"
	"time"

	"myModule/config"
	"myModule/models"
	"myModule/utils"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {

	var input models.LoginRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	var user models.User

	query := `SELECT id, name,email ,password, gender,role FROM users WHERE email=? AND deleted_at IS NULL`
	err := config.DB.QueryRow(query, input.Email).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Gender, &user.Role)

	if err == sql.ErrNoRows {
		utils.Error(c, http.StatusUnauthorized, "Invalid email  password")
		return
	}

	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	if !utils.CheckPassword(user.Password, input.Password) {
		utils.Error(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	token, err := utils.GenerateToken(user.ID, input.Email)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Token generation failed")
		return
	}

	otp, err := utils.GenerateOTP(user.Email)
	if err != nil {
		utils.Error(c, 500, "Failed to generate OTP")
		return
	}

	config.DB.Exec(`UPDATE users SET otp=? WHERE id=?`, otp, user.ID)

	utils.Success(c, gin.H{
		"message": "OTP sent",
		"token":   token,
		"role":    user.Role,
	})
}

func ForgotPassword(c *gin.Context) {
	var input struct {
		Email string `json:"email"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	_, err := utils.GenerateOTP(input.Email)
	if err != nil {
		utils.Error(c, 500, "Failed to generate OTP")
		return
	}

	utils.Success(c, gin.H{
		"message":    "OTP generated",
		"expires_in": "5 minutes",
	})
}

func VerifyOTP(c *gin.Context) {
	var input struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	var dbOtp string
	var expire time.Time

	err := config.DB.QueryRow(
		"SELECT otp, otp_expires_at FROM users WHERE email=? ",
		input.Email,
	).Scan(&dbOtp, &expire)

	if err != nil || dbOtp != input.OTP {
		utils.Error(c, 401, "Invalid OTP")
		return
	}

	if time.Now().After(expire) {
		utils.Error(c, 401, "OTP expired")
		
	_, err = config.DB.Exec(
		`Update users SET otp=NULL ,otp_expires_at=NULL WHERE email=?`,
		input.Email)

	if err != nil {
		utils.Error(c, 500, "OTP not deleted")
		return
	}
	}

	_, err = config.DB.Exec(
		`Update users SET otp=NULL ,otp_expires_at=NULL WHERE email=?`,
		input.Email)

	if err != nil {
		utils.Error(c, 500, "OTP not deleted")
		return
	}

	utils.Success(c, gin.H{"message": "OTP verified"})
}

func ResetPassword(c *gin.Context) {
	var input struct {
		Email       string `json:"email"`
		NewPassword string `json:"newPassword"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	var oldHashed string
	err := config.DB.QueryRow(
		"SELECT password FROM users WHERE email=?",
		input.Email,
	).Scan(&oldHashed)

	if err != nil {
		utils.Error(c, 404, "User not found")
		return
	}

	//password same condition
	if utils.CheckPassword(oldHashed, input.NewPassword) {
		utils.Error(c, 400, "New password cannot be same as old password")
		return
	}

	hashed, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		utils.Error(c, 500, "Password hash failed")
		return
	}

	_, err = config.DB.Exec(
		"UPDATE users SET password=?, otp=NULL WHERE email=?",
		hashed, input.Email,
	)

	if err != nil {
		utils.Error(c, 500, "Password reset failed")
		return
	}

	utils.Success(c, gin.H{"message": "Password updated"})
}
