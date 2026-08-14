package tournament

import "gorm.io/gorm"

// gormModel builds the embedded gorm.Model with a fixed id, so tests can wire
// relations without touching a database.
func gormModel(id uint) gorm.Model {
	return gorm.Model{ID: id}
}
