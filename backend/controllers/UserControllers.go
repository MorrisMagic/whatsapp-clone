package controllers

import (
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
	"whatsapp-backend/initializers"
	"whatsapp-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm/clause"
)

type Sign struct {
	Username string `json:username`
	Password string `json:password`
	Email    string `json:email`
}

type Log struct {
	Username string `json:username`
	Password string `json:password`
}

func Signup(c *gin.Context) {
	var Request Sign

	if err := c.ShouldBindJSON(&Request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
		})
		return
	}

	Request.Username = strings.TrimSpace(Request.Username)
	Request.Email = strings.TrimSpace(Request.Email)

	if len(Request.Username) < 3 || len(Request.Username) > 30 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Username must be between 3 and 30 characters",
		})
		return
	}

	if !strings.Contains(Request.Email, "@") ||
		strings.ContainsAny(Request.Email, "\t\n") ||
		len(Request.Email) > 254 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid email address",
		})
		return
	}

	if utf8.RuneCountInString(Request.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "password must contain at least 8 characters",
		})
		return
	}

	if len(Request.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Password is too long",
		})
		return
	}

	Request.Email = strings.ToLower(Request.Email)

	var existUser models.User

	result := initializers.DB.Where("LOWER(username)=? OR LOWER(email)=?",
		strings.ToLower(Request.Username), Request.Email).First(&existUser)

	if result.Error == nil {
		message := "Username or email already exists"

		if strings.EqualFold(existUser.Username, Request.Username) {
			message = "Username Already exists"
		} else {
			message = "Email already exists"
		}
		c.JSON(http.StatusConflict, gin.H{
			"message": message,
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(Request.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to hash password",
		})
		return
	}

	user := models.User{
		Username:     Request.Username,
		Email:        Request.Email,
		PasswordHash: string(hash),
	}

	result = initializers.DB.Clauses(clause.OnConflict{
		DoNothing: true,
	}).Create(&user)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create user",
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusConflict, gin.H{
			"message": "username or email already exists",
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Account created successfully",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})

}
func Login(c *gin.Context) {
	var Request Log
	err := c.ShouldBindJSON(&Request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid body",
		})
		return
	}
	var user models.User
	initializers.DB.First(&user, "username=?", Request.Username)
	if user.ID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid email or password",
		})
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(Request.Password))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Error hashing",
		})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour * 24 * 30).Unix(),
	})
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT")))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "failed to create token",
		})
		return
	}
	c.SetSameSite(http.SameSiteDefaultMode)
	c.SetCookie("Authorization", tokenString, 3600*24*30, "", "", false, true)

	c.JSON(http.StatusOK, gin.H{})

}
func User(c *gin.Context) {
	cookie, err := c.Cookie("Authorization")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "You are not Unauthorized",
		})
		return
	}
	token, err := jwt.Parse(cookie, func(t *jwt.Token) (any, error) {
		return []byte(os.Getenv("JWT")), nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}
	claims := token.Claims.(jwt.MapClaims)
	var model models.User
	initializers.DB.Find(&model, "id=?", claims["sub"])

	c.JSON(200, gin.H{
		"user": model,
	})
}
func Logout(c *gin.Context) {
	c.SetCookie("Authorization", "", -1, "/", "localhost", false, true)

	c.JSON(201, gin.H{
		"message": "logout",
	})
}
