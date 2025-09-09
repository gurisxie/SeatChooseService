package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"wxcloudrun-golang/db/dao"
	"wxcloudrun-golang/db/model"
)

func SaveSeatChooseInfoHandler(w http.ResponseWriter, r *http.Request) {
	res := &JsonResult{}
	if r.Method != http.MethodPost {
		res.Code = -1
		res.ErrorMsg = fmt.Sprintf("请求方法 %s 不支持", r.Method)
		msg, err := json.Marshal(res)
		if err != nil {
			http.Error(w, "Marshal res 失败", http.StatusBadRequest)
			return
		}
		w.Header().Set("content-type", "application/json")
		w.Write(msg)
	}

	var params *model.SeatChooseInfo
	// 从请求体解析 JSON 数据
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		http.Error(w, "解析 JSON 失败", http.StatusBadRequest)
		return
	}

	result, err := dao.SeatChooseImp.UpsertSeatChooseInfo(params)
	if err != nil {
		res.Code = -2
		res.ErrorMsg = err.Error()
	} else {
		res.Data = result
	}
	msg, err := json.Marshal(res)
	if err != nil {
		http.Error(w, "Marshal res 失败", http.StatusBadRequest)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.Write(msg)
}

func GetSeatChooseInfoHandler(w http.ResponseWriter, r *http.Request) {
	res := &JsonResult{}

	if r.Method != http.MethodGet {
		res.Code = -1
		res.ErrorMsg = fmt.Sprintf("请求方法 %s 不支持", r.Method)
		msg, err := json.Marshal(res)
		if err != nil {
			http.Error(w, "Marshal res 失败", http.StatusBadRequest)
			return
		}
		w.Header().Set("content-type", "application/json")
		w.Write(msg)
	}

	var params *model.SeatChooseInfo
	// 从请求体解析 JSON 数据
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		http.Error(w, "解析 JSON 失败", http.StatusBadRequest)
		return
	}

	result, err := dao.SeatChooseImp.GetSeatChooseInfo(params.Id)
	if err != nil {
		res.Code = -2
		res.ErrorMsg = err.Error()
	} else {
		res.Data = result
	}
	msg, err := json.Marshal(res)
	if err != nil {
		http.Error(w, "Marshal res 失败", http.StatusBadRequest)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.Write(msg)
}

func GetSeatChooseListHandler(w http.ResponseWriter, r *http.Request) {
	res := &JsonResult{}

	if r.Method != http.MethodGet {
		res.Code = -1
		res.ErrorMsg = fmt.Sprintf("请求方法 %s 不支持", r.Method)
		msg, err := json.Marshal(res)
		if err != nil {
			http.Error(w, "Marshal res 失败", http.StatusBadRequest)
			return
		}
		w.Header().Set("content-type", "application/json")
		w.Write(msg)
	}

	result, err := dao.SeatChooseImp.GetSeatChooseList()
	if err != nil {
		res.Code = -2
		res.ErrorMsg = err.Error()
	} else {
		res.Data = result
	}
	msg, err := json.Marshal(res)
	if err != nil {
		http.Error(w, "Marshal res 失败", http.StatusBadRequest)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.Write(msg)
}
