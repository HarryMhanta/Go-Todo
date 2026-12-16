package errors

import (
	"encoding/json"
	"net/http"
)

// var ErrorNotFound = errors.New("todo not found")

func WriteError(w http.ResponseWriter, status int, v any) error {
	data, err := json.Marshal(v) // encode first, so a failure can still be reported
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(data)
	return err
}
