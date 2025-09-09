package dao

import (
	"errors"
	"wxcloudrun-golang/db"
	"wxcloudrun-golang/db/model"
)

const seat_choose_tableName = "SeatChoose"

func (imp *SeatChooseInterfaceImp) GetSeatChooseList() ([]*model.SeatChooseInfo, error) {
	var err error
	var counter []*model.SeatChooseInfo

	cli := db.Get()
	err = cli.Table(seat_choose_tableName).Find(&counter).Error

	return counter, err
}

func (imp *SeatChooseInterfaceImp) GetSeatChooseInfo(id int32) (*model.SeatChooseInfo, error) {
	var err error
	var counter = new(model.SeatChooseInfo)

	cli := db.Get()
	err = cli.Table(seat_choose_tableName).Where("id = ?", id).First(counter).Error

	return counter, err
}

func (imp *SeatChooseInterfaceImp) UpsertSeatChooseInfo(counter *model.SeatChooseInfo) (*model.SeatChooseInfo, error) {
	if counter == nil {
		return nil, errors.New("model is nil")
	}

	created := true
	if counter.Id != 0 {
		created = false
	}

	cli := db.Get()
	if created {
		result := cli.Table(seat_choose_tableName).Create(&counter)
		if result.Error != nil {
			return nil, result.Error
		}
		return counter, nil
	}

	err := cli.Table(seat_choose_tableName).Save(&counter).Error
	if err != nil {
		return nil, err
	}
	return counter, nil
}
