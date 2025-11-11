package helper

import (
	"encoding/json"
	"log"
	"net/http"

	"go.uber.org/zap"
)

//go:generate easytags $GOFILE
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type Responder interface {
	OutputJSON(w http.ResponseWriter, responseData interface{})
	OutputJSONError(w http.ResponseWriter, status int, errMsg string)
}

type Respond struct {
	log *zap.Logger
	Decoder *json.Decoder
}

func NewResponder(logger *zap.Logger, decoder *json.Decoder) Responder {
	return &Respond{log: logger, Decoder: decoder}
}

func (r *Respond) OutputJSON(w http.ResponseWriter, responseData interface{}) {
	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	if err := json.NewEncoder(w).Encode(responseData); err != nil {
		r.log.Error("failed to encode json", zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (r *Respond) OutputJSONError(w http.ResponseWriter, status int, errMsg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	errorResponse := Response{
			Success: false,
			Message: errMsg,
	}

	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
			log.Printf("Failed to encode error response: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

