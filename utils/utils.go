package utils

import (
    "encoding/json"
    "net/http"
)

func RespondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    if err := json.NewEncoder(w).Encode(data); err != nil {
        RespondWithError(w, http.StatusInternalServerError, err.Error())
    }
}

func RespondWithError(w http.ResponseWriter, statusCode int, message string) {
    RespondWithJSON(w, statusCode, map[string]string{"error": message})
}
