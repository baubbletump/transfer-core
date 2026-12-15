package users

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/baubbletump/transfer-core/utils"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /transfer/{userID}", h.getUser)
	mux.HandleFunc("POST /transfer/", h.newUser)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := h.service.GetUser(r.Context(), userID)
	if err != nil {
		fmt.Println(err)
		if errors.Is(err, ErrNotFound) {
			utils.WriteError(w, http.StatusNotFound, "user not found")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	utils.WriteJSON(w, http.StatusOK, user)
}

func (h *Handler) newUser(w http.ResponseWriter, r *http.Request) {
	var user UserRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	err := dec.Decode(&user)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}

	userID, err := h.service.NewUser(r.Context(), user)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, userID)
}
