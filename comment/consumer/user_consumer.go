package consumer

import (
	"comment/entity"
	"comment/helper"
	"log"

	"gorm.io/gorm"
)

func StartConsumers(db *gorm.DB) {
	go consumeUserUpdated(db)
}

func consumeUserUpdated(db *gorm.DB) {
	helper.ConsumeUserUpdated("comment.user.updated", func(event helper.UserUpdatedEvent) {
		result := db.Model(&entity.Comment{}).
			Where("user_id = ?", event.UserID).
			Update("name", event.NewName)

		if result.Error != nil {
			log.Printf("[Comment Consumer] Error update: %v", result.Error)
			return
		}
		log.Printf("[Comment Consumer] Updated %d comment for user %s", result.RowsAffected, event.UserID)
	})
}
