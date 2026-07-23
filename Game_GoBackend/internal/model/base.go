package model

import "time"

// BaseModel 对齐 Java BaseEntity: id(自增) + createdAt + updatedAt。
// GORM 对 SQLite 使用 INTEGER PRIMARY KEY AUTOINCREMENT。
// created_at / updated_at 由 GORM 自动填充(对齐 Java MetaObjectHandler), SQLite 无 ON UPDATE CURRENT_TIMESTAMP。
type BaseModel struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}
