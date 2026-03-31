package consumer

import (
	"log"
	"post/entity"
	"post/helper"

	"gorm.io/gorm"
)

func StartConsumers(db *gorm.DB) {
	go consumeUserUpdated(db)
}

func consumeUserUpdated(db *gorm.DB) {
	helper.ConsumeUserUpdated("post.user.updated", func(event helper.UserUpdatedEvent) {
		result := db.Model(&entity.Post{}).
			Where("created_by = ?", event.UserID).
			Update("name", event.NewName)

		if result.Error != nil {
			log.Printf("[Post Consumer] Error update: %v", result.Error)
			return
		}
		log.Printf("[Post Consumer] Updated %d posts for user %s", result.RowsAffected, event.UserID)
	})
}
