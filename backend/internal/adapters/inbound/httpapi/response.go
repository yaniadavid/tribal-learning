package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"tribal-learning/backend/internal/domain/shared"
)

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	statusCode := http.StatusInternalServerError
	message := "internal server error"
	code := string(shared.ErrorKindInternal)

	var appErr *shared.AppError
	if errors.As(err, &appErr) {
		code = string(appErr.Kind)
		message = appErr.Error()
		statusCode = statusCodeForKind(appErr.Kind)
	} else {
		if kind := courseErrorKind(err); kind != shared.ErrorKindInternal {
			code = string(kind)
			message = err.Error()
			statusCode = statusCodeForKind(kind)
		} else if kind := evaluationErrorKind(err); kind != shared.ErrorKindInternal {
			code = string(kind)
			message = err.Error()
			statusCode = statusCodeForKind(kind)
		} else if kind := metricsErrorKind(err); kind != shared.ErrorKindInternal {
			code = string(kind)
			message = err.Error()
			statusCode = statusCodeForKind(kind)
		}
	}

	writeJSON(w, statusCode, errorResponse{
		Error: errorBody{
			Code:    code,
			Message: message,
		},
	})
}

func statusCodeForKind(kind shared.ErrorKind) int {
	switch kind {
	case shared.ErrorKindValidation:
		return http.StatusBadRequest
	case shared.ErrorKindUnauthorized:
		return http.StatusUnauthorized
	case shared.ErrorKindForbidden:
		return http.StatusForbidden
	case shared.ErrorKindNotFound:
		return http.StatusNotFound
	case shared.ErrorKindConflict:
		return http.StatusConflict
	case shared.ErrorKindUnavailable:
		return http.StatusServiceUnavailable
	case shared.ErrorKindNotImplemented:
		return http.StatusNotImplemented
	default:
		return http.StatusInternalServerError
	}
}
