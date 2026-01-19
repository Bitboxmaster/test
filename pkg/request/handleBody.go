package request

import (
	"backend/pkg/resp"
	"net/http"
)

func HandleBody[T any](w *http.ResponseWriter, r *http.Request) (*T, error) {
	body, err := Decode[T](r.Body)
	if err != nil {
		resp.Json(*w, "invalid decode", http.StatusBadRequest)
		return nil, err
	}
	if err = IsValid(body); err != nil {
		resp.Json(*w, "invalid request", http.StatusBadRequest)
		return nil, err
	}
	return &body, nil
}
