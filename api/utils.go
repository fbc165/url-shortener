package api

import (
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"net/http"
)

func Gen_url_code() string {
	const valid_chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVXWYZ0123456789"
	const length = 7
	byts := make([]byte, length)
	for i := range length {
		byts[i] = valid_chars[rand.IntN(len(valid_chars))]
	}

	return string(byts)
}

func SendJSON(w http.ResponseWriter, resp Response, status int) {
	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("faile to marshal json data", "error", err)
		SendJSON(
			w,
			Response{Error: "somenthing went wrong"},
			http.StatusInternalServerError,
		)
		return
	}
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("failed to write response to client", "error", err)
		return
	}
}
