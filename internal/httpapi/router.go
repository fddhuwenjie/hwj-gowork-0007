package httpapi

import (
	"net/http"

	"beaconbattery/internal/service"
)

func NewRouter(svc *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/beacons", requireMethod(http.MethodPost, registerBeacon(svc)))
	mux.HandleFunc("/batteries", requireMethod(http.MethodPost, registerBattery(svc)))
	mux.HandleFunc("/batteries/", requireMethod(http.MethodPost, scrapBattery(svc)))
	mux.HandleFunc("/installations", requireMethod(http.MethodPost, installBattery(svc)))
	mux.HandleFunc("/installations/expiring", requireMethod(http.MethodGet, listExpiringBatteries(svc)))
	mux.HandleFunc("/installations/", requireMethod(http.MethodPost, removeBattery(svc)))
	return mux
}

func requireMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}
