package dao

import (
	"wxcloudrun-golang/db/model"
)

type SeatChooseInterface interface {
	GetSeatChooseInfo(id int32) (*model.SeatChooseInfo, error)
	GetSeatChooseList() ([]*model.SeatChooseInfo, error)
	UpsertSeatChooseInfo(counter *model.SeatChooseInfo) (*model.SeatChooseInfo, error)
}

type SeatChooseInterfaceImp struct{}

// Imp 实现实例
var SeatChooseImp SeatChooseInterface = &SeatChooseInterfaceImp{}
