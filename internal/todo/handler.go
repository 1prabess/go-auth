package todo

import (
	"encoding/json"
	"go-auth/internal/auth"
	"go-auth/internal/response"
	"go-auth/internal/validator"
	"net/http"
)

type Handler struct {
	service TodoService
}

func NewHandler(service TodoService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.GetUserFromRequest(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateTodoRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := validator.Validate.Struct(req); err != nil {
		errors := validator.GetValidationErrors(err)
		response.ValidationError(w, http.StatusBadRequest, errors)
		return
	}

	res, err := h.service.Create(r.Context(), &req, user.UserID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create todo")
		return
	}

	response.Success(w, http.StatusCreated, res)

}
