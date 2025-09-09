package model

import "time"

type SeatChooseInfo struct {
	Id        int32     `gorm:"column:id" json:"id"`
	Data      string    `gorm:"column:data" json:"data"`
	CreatedAt time.Time `gorm:"column:createdAt" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updatedAt" json:"updatedAt"`
}
