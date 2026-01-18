package utils

import (
	"encoding/json"
	"time"

	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
)

func LogAction(userID uint, action string, entity string, entityID uint, oldValue interface{}, newValue interface{}) {
	oldJSON, _ := json.Marshal(oldValue)
	newJSON, _ := json.Marshal(newValue)

	log := models.AuditLog{
		UserID:    userID,
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		OldValue:  string(oldJSON),
		NewValue:  string(newJSON),
		Timestamp: time.Now(),
	}

	db.DB.Create(&log)
}
