package main

import (
	"fmt"
	"log"
	"net/http"
	"wxcloudrun-golang/db"
	"wxcloudrun-golang/service"
)

func main() {
	if err := db.Init(); err != nil {
		panic(fmt.Sprintf("mysql init failed with %+v", err))
	}

	http.HandleFunc("/", service.IndexHandler)
	http.HandleFunc("/api/count", service.CounterHandler)

	http.HandleFunc("/api/seatChoose/get", service.GetSeatChooseInfoHandler)
	http.HandleFunc("/api/seatChoose/upsert", service.SaveSeatChooseInfoHandler)
	http.HandleFunc("/api/seatChoose/list", service.GetSeatChooseListHandler)

	log.Fatal(http.ListenAndServe(":80", nil))
}
