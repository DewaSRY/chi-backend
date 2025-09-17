package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/DewaSRY/chi-backend/internal/domain"
	"github.com/DewaSRY/chi-backend/internal/dto"
	"github.com/DewaSRY/chi-backend/internal/utils"
	"github.com/go-chi/chi"
)

type UserHandler struct {
	userService domain.UserService
}

func NewUserHandler(userService domain.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// @Summary Create User
// @Description Returns a single user.
// @Tags users
// @Param request body dto.CreateUserRequest true "User payload"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} dto.ErrorResponse
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "invalid_request_body")
		return
	}

	if err := utils.ValidateStruct(req); err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.CreateUser(
		req.Email, req.Name, req.Password,
	)
	if err != nil {
		if err == domain.ErrUserAlreadyExists {
			utils.WriteErrorResponse(w, http.StatusConflict, "user_already_exits")
			return
		}
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed_to_create_user")
		return
	}

	response := dto.UserResponse{
		ID:        user.Id,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreateAt,
		UpdatedAt: user.UpdateAt,
	}

	utils.WriteJSONResponse(w, http.StatusCreated, response)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	user, err := h.userService.GetUser(id)
	if err != nil {
		if err == domain.ErrUserNotFound {
			utils.WriteErrorResponse(w, http.StatusNotFound, "User not found")
			return
		}
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to get user")
		return
	}

	response := dto.UserResponse{
		ID:        user.Id,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreateAt,
		UpdatedAt: user.UpdateAt,
	}

	utils.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *UserHandler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Post("/", h.CreateUser)
		r.Get("/{id}", h.GetUser)
		// r.Delete("/{id}", h.DeleteUser)
	})
}
