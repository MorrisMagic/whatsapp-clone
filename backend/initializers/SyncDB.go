package initializers

import (
	"fmt"
	"whatsapp-backend/models"
)

func SyncDB() {
	err := DB.AutoMigrate(&models.User{}, &models.Message{})

	if err != nil {
		panic(fmt.Sprintf("Error migrating database: %v", err))
	}

	fmt.Printf("Database migrated successfully!!")

}
