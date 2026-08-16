package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"beaconbattery/internal/domain"
	"beaconbattery/internal/service"
)

func pathID(path, prefix, suffix string) string {
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return ""
	}
	id := strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
	if id == "" || strings.Contains(id, "/") {
		return ""
	}
	return id
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// registerBeacon 登记航标
func registerBeacon(svc *service.Service) http.HandlerFunc {
	type request struct {
		Name     string `json:"name"`
		Location string `json:"location"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if req.Name == "" || req.Location == "" {
			writeError(w, http.StatusBadRequest, domain.ErrInvalidTime)
			return
		}
		b, err := svc.RegisterBeacon(req.Name, req.Location)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, b)
	}
}

// registerBattery 登记电池批次
func registerBattery(svc *service.Service) http.HandlerFunc {
	type request struct {
		BatchNumber    string    `json:"batch_number"`
		ProductionDate time.Time `json:"production_date"`
		ExpiryDate     time.Time `json:"expiry_date"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		b, err := svc.RegisterBattery(req.BatchNumber, req.ProductionDate, req.ExpiryDate)
		if err != nil {
			if err == domain.ErrInvalidTime {
				writeError(w, http.StatusBadRequest, err)
			} else {
				writeError(w, http.StatusInternalServerError, err)
			}
			return
		}
		writeJSON(w, http.StatusCreated, b)
	}
}

// scrapBattery 报废电池
func scrapBattery(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 路径 /batteries/{id}/scrap
		id := pathID(r.URL.Path, "/batteries/", "/scrap")
		if id == "" {
			writeError(w, http.StatusBadRequest, domain.ErrNotFound)
			return
		}
		if err := svc.ScrapBattery(id); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "scrapped"})
	}
}

// installBattery 安装电池
func installBattery(svc *service.Service) http.HandlerFunc {
	type request struct {
		BeaconID    string    `json:"beacon_id"`
		BatteryID   string    `json:"battery_id"`
		InstalledAt time.Time `json:"installed_at"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if req.BeaconID == "" || req.BatteryID == "" {
			writeError(w, http.StatusBadRequest, domain.ErrNotFound)
			return
		}
		if req.InstalledAt.IsZero() {
			req.InstalledAt = time.Now()
		}
		rec, err := svc.InstallBattery(req.BeaconID, req.BatteryID, req.InstalledAt)
		if err != nil {
			status := http.StatusInternalServerError
			switch err {
			case domain.ErrBatteryScrapped, domain.ErrBatteryInUse, domain.ErrBatteryNotAvailable, domain.ErrBeaconNotFound:
				status = http.StatusBadRequest
			}
			writeError(w, status, err)
			return
		}
		writeJSON(w, http.StatusCreated, rec)
	}
}

// removeBattery 拆下电池
func removeBattery(svc *service.Service) http.HandlerFunc {
	type request struct {
		RemovedAt time.Time `json:"removed_at"`
		Reason    string    `json:"reason"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		id := pathID(r.URL.Path, "/installations/", "/remove")
		if id == "" {
			writeError(w, http.StatusBadRequest, domain.ErrNotFound)
			return
		}
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if req.RemovedAt.IsZero() {
			req.RemovedAt = time.Now()
		}
		if err := svc.RemoveBattery(id, req.RemovedAt, req.Reason); err != nil {
			status := http.StatusInternalServerError
			switch err {
			case domain.ErrNotFound, domain.ErrAlreadyRemoved, domain.ErrInvalidTime:
				status = http.StatusBadRequest
			}
			writeError(w, status, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
	}
}

// listExpiringBatteries 查询即将到期
func listExpiringBatteries(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		daysStr := r.URL.Query().Get("days")
		days := 30
		if daysStr != "" {
			d, err := strconv.Atoi(daysStr)
			if err != nil || d < 0 {
				writeError(w, http.StatusBadRequest, domain.ErrInvalidTime)
				return
			}
			days = d
		}
		list, err := svc.ListExpiringBatteries(days)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}
