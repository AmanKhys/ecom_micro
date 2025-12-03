package httpresponse

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    int         `json:"code"`
}

// WriteSuccess sends a standardized success response.
func WriteSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := APIResponse{
		Success: true,
		Data:    data,
		Code:    statusCode,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		logrus.WithFields(logrus.Fields{
			"status": statusCode,
			"data":   data,
			"error":  err.Error(),
		}).Error("failed to write success response")
	}
}

// WriteError sends a standardized error response.
func WriteError(w http.ResponseWriter, statusCode int, errMsg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := APIResponse{
		Success: false,
		Error:   errMsg,
		Code:    statusCode,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		logrus.WithFields(logrus.Fields{
			"status": statusCode,
			"msg":    errMsg,
			"error":  err.Error(),
		}).Error("failed to write error response")
	}
}

func somethign() {
}
