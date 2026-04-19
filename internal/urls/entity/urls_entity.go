package urls_entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Urls struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Code       string     `gorm:"size:16;uniqueIndex:idx_urls_code;not null" json:"code"`
	Url        string     `gorm:"not null;index:idx_urls_url" json:"url"`
	ExpiresAt  *time.Time `json:"expires_at"`
	ClickCount int64      `gorm:"not null;default:0" json:"click_count"`
	CreatedAt  time.Time  `gorm:"not null;autoCreateTime;index:idx_urls_created_at,sort:desc" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"not null;autoUpdateTime" json:"updated_at"`

	Clicks []Clicks `gorm:"foreignKey:UrlID;constraint:OnDelete:CASCADE"`
}

func (u *Urls) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New()
	return
}

type Clicks struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UrlID     uuid.UUID `gorm:"type:uuid;not null;index:idx_clicks_url_id" json:"url_id"`
	ClickedAt time.Time `gorm:"not null;autoCreateTime;index:idx_clicks_clicked_at" json:"clicked_at"`
}
