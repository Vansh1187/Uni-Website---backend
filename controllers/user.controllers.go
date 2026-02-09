package controllers

import (
	"database/sql"
	"fmt"
	"myModule/config"
	"myModule/models"
	"myModule/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		// c.JSON(400, gin.H{
		// 	"error": err.Error()})
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// result,err := config.DB.Exec(query,user.Name, user.Email, user.Age , user.Password)

	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to hash Password")
		return
	}
	user.Password = hashedPassword

	query := `INSERT INTO users (name, email, password,gender,role) VALUES(?, ?, ? , ?,?)`
	result, err := config.DB.Exec(query, user.Name, user.Email, user.Password, user.Gender, user.Role)

	if err != nil {
		// c.JSON(500, gin.H{
		// 	"error": err.Error(),
		// })
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	id, _ := result.LastInsertId()
	user.ID = int(id)
	// user.Password = ""

	// c.JSON(200,user)
	utils.Success(c, user)
	fmt.Println("User Created successfully")
}

// Read All users

// func GetUsers(c *gin.Context) {
// 	var users []models.User

// 	query := `SELECT id,name, email, password, gender, role FROM users`

// 	rows, err := config.DB.Query(query)
// 	if err != nil {
// 		utils.Error(c, http.StatusInternalServerError, err.Error())
// 	}
// 	defer rows.Close()

// 	for rows.Next() {
// 		var user models.User
// 		err := rows.Scan(
// 			&user.ID,
// 			&user.Name,
// 			&user.Email,
// 			&user.Password,
// 			&user.Gender,
// 			&user.Role,
// 		)
// 		if err != nil {
// 			utils.Error(c, http.StatusInternalServerError, err.Error())
// 			return
// 		}
// 		users = append(users, user)
// 	}
// 	utils.Success(c, users)
// 	fmt.Println("All users selected")
// }


func GetUsers(c *gin.Context) {
	filter := c.Query("type") 
	var (
		rows *sql.Rows
		err  error
	)

	switch filter {
	case "active":
		rows, err = config.DB.Query(`
			SELECT id, name, email, gender, role , deleted_at
			FROM users
			WHERE deleted_at IS NULL
		`)

	case "inactive":
		rows, err = config.DB.Query(`
			SELECT id, name, email, gender, role , deleted_at
			FROM users
			WHERE deleted_at IS NOT NULL
			ORDER BY deleted_at DESC
		`)

	default: 
		rows, err = config.DB.Query(`
			SELECT id, name, email, gender, role , deleted_at
			FROM users
		`)
	}

	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var users []gin.H
	for rows.Next() {
		var id int
		var name, email, gender, role string
		var deletedAt sql.NullTime

		err := rows.Scan(&id, &name, &email, &gender, &role , &deletedAt)
		if err != nil {
			utils.Error(c, 500, err.Error())
			return
		}

		user := gin.H{
			"id":     id,
			"name":   name,
			"email":  email,
			"gender": gender,
			"role":   role,
		}
		
		if deletedAt.Valid {
			user["deleted_at"] = deletedAt.Time
		}

		users = append(users, user)
	}

	utils.Success(c, users)
}


// Read Single User

func GetUserByID(c *gin.Context) {

id := c.Param("id")
	userID, err := strconv.Atoi(id)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid user id")
		return
	}

	var user models.User

	query := `SELECT id, name, email, gender FROM users WHERE id=?`

	err = config.DB.QueryRow(query, userID).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Gender,
	
	)

	if err == sql.ErrNoRows {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(c, user)
}

// Update user
// func UpdateUser(c *gin.Context) {
// 	id := c.Param("id")
// 	var user models.Admin

// 	if err := c.ShouldBindJSON(&user); err != nil {
// 		utils.Error(c, http.StatusBadRequest, "error aa gya")
// 		return
// 	}
// 	// hashedPassword, err := utils.HashPassword(user.Password)
// 	// if err != nil {
// 	// 	utils.Error(c, http.StatusInternalServerError, "Failed to hash password")
// 	// 	return
// 	// }
// 	// user.Password=hashedPassword
// 	query := `UPDATE users SET name=?, email=? , gender=?, role=? WHERE id=?`

// 	result, err := config.DB.Exec(query, user.Name, user.Email,user.Gender,user.Role, id)
// 	if err != nil {
// 		utils.Error(c, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	rows, err := result.RowsAffected()

// 	if err != nil {
// 		utils.Error(c, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	if rows == 0 {
// 		utils.Error(c, http.StatusNotFound, "User not found")
// 		return
// 	}

// 	user.ID, _ = strconv.Atoi(id)
// 	// user.Password = ""
// 	utils.Success(c, user)
// }

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.Admin

	if err := c.ShouldBindJSON(&user); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	query := `UPDATE users SET name=?, email=?, gender=?, role=? WHERE id=?`

	result, err := config.DB.Exec(
		query,
		user.Name,
		user.Email,
		user.Gender,
		user.Role,
		id,
	)

	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	rows, err := result.RowsAffected()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	if rows == 0 {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}

	user.ID, _ = strconv.Atoi(id)
	utils.Success(c, user)
}

// Delete User

func DeleteuUser(c *gin.Context) {
	id := c.Param("id")

	query := `UPDATE users SET deleted_at = NOW() WHERE id=? AND deleted_at IS NULL`

	result, err := config.DB.Exec(query, id)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	rows, err := result.RowsAffected()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	if rows == 0 {
		utils.Error(c, http.StatusNotFound, "User not found")
		return
	}
	utils.Success(c, "user deleted successfully")
}

