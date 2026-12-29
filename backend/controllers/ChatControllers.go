package controllers

import (
	"net/http"
	"strconv"
	"whatsapp-backend/initializers"
	"whatsapp-backend/models"

	"github.com/gin-gonic/gin"
)

func AllContancts(c *gin.Context) {
	userID := c.GetUint("userID") //from middleware

	var users []models.User

	result := initializers.DB.Model(&models.User{}).
		Select("id", "username", "email").Where("id<>?", userID).Find(&users)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to fetch users",
		})
		return
	}

	var response []gin.H

	for _, user := range users {
		response = append(response, gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"created_at": user.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"users": response,
	})

}
func GetMessages(c *gin.Context) {
	userID := c.GetUint("userID")

	receiverID, err := strconv.ParseInt(c.Param("id"), 10, 32)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid user ID",
		})
		return
	}
	var messages []models.Message

	result := initializers.DB.
		Where("(sender_id=? AND receiver_id=?)OR(sender_id=? AND receiver_id=?)",
			userID, receiverID, receiverID, userID,
		).Order("created_at ASC").Find(&messages)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not fetch messages",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}
