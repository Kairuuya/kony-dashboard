package httpserver

import (
	"encoding/json"
	"net/http"
)

type HealthPinger interface {
	Ping(req *http.Request) error
}

func LiveHandler(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func ReadinessHandler(pinger HealthPinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if pinger == nil {
			WriteError(w, http.StatusServiceUnavailable, "dependency_unavailable", "database connection is not configured", nil)
			return
		}
		if err := pinger.Ping(r); err != nil {
			WriteError(w, http.StatusServiceUnavailable, "dependency_unavailable", "database readiness check failed", nil)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields"`
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, code, message string, fields []FieldError) {
	if fields == nil {
		fields = []FieldError{}
	}
	WriteJSON(w, status, map[string]ErrorBody{
		"error": {
			Code:    code,
			Message: message,
			Fields:  fields,
		},
	})
}
