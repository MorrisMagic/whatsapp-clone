package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"whatsapp-backend/initializers"
	"whatsapp-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/olahol/melody"
)

type MessageInput struct {
	ReceiverID uint   `json:"receiver_id"`
	Content    string `json:"content"`
}
type MessageReponse struct {
	ID         uint   `json:"id"`
	SenderID   uint   `json:"sender_id"`
	ReceiverID uint   `json:"receiver_id"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

func NewMelody() *melody.Melody {
	m := melody.New()

	m.HandleConnect(func(s *melody.Session) {
		log.Println("user connected :", s.MustGet("UserID"))
	})
	m.HandleMessage(func(s *melody.Session, msg []byte) {
		var input MessageInput

		err := json.Unmarshal(msg, &input)
		if err != nil {
			log.Println("Error unmarshaling response", err)

			return
		}
		userIDValue := s.MustGet("UserID")
		senderID := userIDValue.(uint)

		if input.ReceiverID == 0 ||
			input.ReceiverID == senderID ||
			strings.TrimSpace(input.Content) == "" ||
			len(input.Content) > 4000 {
			log.Fatal("Error message", err)
			return
		}

		var receiver models.User
		err = initializers.DB.First(&receiver, input.ReceiverID).Error
		if err != nil {
			log.Fatal("err saving the message", err)

			return
		}
		message := models.Message{
			SenderID:   senderID,
			ReceiverID: input.ReceiverID,
			Content:    input.Content,
		}
		err = initializers.DB.Create(&message).Error
		if err != nil {
			log.Fatal("error creating the message", err)

			return
		}
		response := MessageReponse{
			ID:         message.ID,
			SenderID:   message.SenderID,
			ReceiverID: message.ReceiverID,
			Content:    message.Content,
			CreatedAt:  message.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		payload, err := json.Marshal(response)
		if err != nil {
			log.Fatal("error marshaling response", err)
		}
		m.BroadcastFilter(payload, func(s *melody.Session) bool {
			otherID, ok := s.Get("UserID")
			if !ok {
				return false
			}
			sessionID, ok := otherID.(uint)
			if !ok {
				return false
			}
			return sessionID == input.ReceiverID || sessionID == senderID
		})
		fmt.Println(response)

	})
	m.HandleDisconnect(func(s *melody.Session) {
		log.Println("user disconnected :", s.MustGet("UserID"))
	})
	return m
}
func WebsocketHandler(m *melody.Melody) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		cookie, err := ctx.Cookie("Authorization")
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "failed",
			})
			return
		}
		token, err := jwt.Parse(cookie, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(os.Getenv("JWT")), nil
		})
		if err != nil || !token.Valid {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "Unauthorized",
			})
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid claims",
			})
			return
		}
		userID, ok := claims["sub"].(float64)
		if !ok || userID <= 0 {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid user ID",
			})
			return
		}

		m.HandleRequestWithKeys(
			ctx.Writer,
			ctx.Request,
			map[string]interface{}{
				"UserID": uint(userID),
			},
		)
	}
}
