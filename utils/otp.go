package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"myModule/config"
	"time"
)

func GenerateOTP(email string) (string,error) {
	max := big.NewInt(9000)
	n, _ := rand.Int(rand.Reader, max)

	otp := n.Int64() + 1000
	otpStr := fmt.Sprintf("%04d", otp)

	otpExpiry := time.Now().Add(5 * time.Minute)
	
	_, err := config.DB.Exec(
		`Update users SET otp =? , otp_expires_at=? WHERE email=?`, otpStr,
		otpExpiry, email,
	)

	if err != nil {
		return  "",err
	}
	return otpStr,nil
}
