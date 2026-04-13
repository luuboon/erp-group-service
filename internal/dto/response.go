package dto

import (
	"encoding/json"
	"net/http"
)

// ─── Requests ─────────────────────────────────────────────────────

type CreateGroupRequest struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Level    string `json:"level"`
}

func (r *CreateGroupRequest) Validate() string {
	if r.Name == "" {
		return "nombre es requerido"
	}
	return ""
}

type UpdateGroupRequest struct {
	Name     *string `json:"name"`
	Category *string `json:"category"`
	Level    *string `json:"level"`
	Status   *string `json:"status"`
}

type AddMemberRequest struct {
	UserID string `json:"userId"`
}

func (r *AddMemberRequest) Validate() string {
	if r.UserID == "" {
		return "userId es requerido"
	}
	return ""
}

// ─── Response universal ───────────────────────────────────────────

type ApiResponse[T any] struct {
	StatusCode int    `json:"statusCode"`
	IntOpCode  string `json:"intOpCode"`
	Data       []T    `json:"data"`
}

type ErrorResponse struct {
	StatusCode int    `json:"statusCode"`
	IntOpCode  string `json:"intOpCode"`
	Data       []any  `json:"data"`
	Message    string `json:"message"`
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, statusCode int, opCode, message string) {
	writeJSON(w, statusCode, ErrorResponse{
		StatusCode: statusCode,
		IntOpCode:  opCode,
		Data:       []any{},
		Message:    message,
	})
}

func OK[T any](w http.ResponseWriter, data ...T) {
	writeJSON(w, http.StatusOK, ApiResponse[T]{
		StatusCode: 200, IntOpCode: "SxGS200", Data: data,
	})
}

func Created[T any](w http.ResponseWriter, data ...T) {
	writeJSON(w, http.StatusCreated, ApiResponse[T]{
		StatusCode: 201, IntOpCode: "SxGS201", Data: data,
	})
}

func BadRequest(w http.ResponseWriter, msg string)    { writeError(w, 400, "SxGS400", msg) }
func Unauthorized(w http.ResponseWriter, msg string)  { writeError(w, 401, "SxGS401", msg) }
func Forbidden(w http.ResponseWriter, msg string)     { writeError(w, 403, "SxGS403", msg) }
func NotFound(w http.ResponseWriter, msg string)      { writeError(w, 404, "SxGS404", msg) }
func Conflict(w http.ResponseWriter, msg string)      { writeError(w, 409, "SxGS409", msg) }
func InternalError(w http.ResponseWriter, msg string) { writeError(w, 500, "SxGS500", msg) }
