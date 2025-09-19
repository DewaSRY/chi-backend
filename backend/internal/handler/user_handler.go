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

type userHandler struct {
	userService domain.UserService
}

func NewUserHandler(userService domain.UserService) *userHandler {
	return &userHandler{userService: userService}
}

// @Summary Create User
// @Description Returns a single user.
// @Tags users
// @Param request body dto.CreateUserRequest true "User payload"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users [post]
func (h *userHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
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

// @Summary Get User By Id
// @Description Returns a single user by its ID.
// @Tags users
// @Param id path int true "User ID"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users/{id} [get]
func (h *userHandler) GetUser(w http.ResponseWriter, r *http.Request) {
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

// @Summary Authenticate User
// @Description Returns a single user.
// @Tags users
// @Param request body dto.AuthRequest true "Auth payload"
// @Success 200 {object} dto.UserResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users/auth [post]
func (h *userHandler) AuthenticateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "invalid_request_body")
		return
	}

	if err := utils.ValidateStruct(req); err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.AuthenticateUser(
		req.Email, req.Password,
	)

	if err != nil {
		if err == domain.ErrInvalidCredentials {
			utils.WriteErrorResponse(w, http.StatusUnauthorized, "failed_to_authentication")
			return
		}
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed_to_authentication")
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

// @Summary Patch User By Id
// @Description Returns a single user by its ID.
// @Tags users
// @Param id path int true "User ID"
// @Param request body dto.UpdateUserRequest true "Auth payload"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users/{id} [patch]
func (h *userHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID")
		return
	}
	var req dto.UpdateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "invalid_request_body")
		return
	}

	if err := utils.ValidateStruct(req); err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.UpdateUser(
		id, req.Name,
	)

	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed_to_update_user_by")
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

// @Summary Delete User By Id
// @Description Returns a single user by its ID.
// @Tags users
// @Param id path int true "User ID"
// @Success 200 {object} dto.SuccessResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users/{id} [DELETE]
func (h *userHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.userService.DeleteUser(id); err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed_to_delete_user_by")
		return
	}

	response := dto.SuccessResponse{
		Message: "success_delete_user",
		Code:    http.StatusNoContent,
	}

	utils.WriteJSONResponse(w, http.StatusOK, response)

}

func (h *userHandler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Post("/", h.CreateUser)
		r.Get("/{id}", h.GetUser)
		r.Post("/auth", h.AuthenticateUser)
		r.Patch("/{id}", h.UpdateUser)
		r.Delete("/{id}", h.DeleteUser)
	})
}
