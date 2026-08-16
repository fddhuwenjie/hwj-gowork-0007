package main

import (
	"log"
	"net/http"
	"time"

	"beaconbattery/internal/clock"
	"beaconbattery/internal/httpapi"
	"beaconbattery/internal/service"
	"beaconbattery/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	realClock := clock.RealClock{}
	svc := service.NewService(memStore, realClock)
	router := httpapi.NewRouter(svc)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	log.Println("航标蓄电池更换记录服务启动，监听 :8080")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务启动失败: %v", err)
	}
}
