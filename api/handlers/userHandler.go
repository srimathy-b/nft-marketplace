package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"nft-marketplace/internal/models"
	"nft-marketplace/internal/services"
	"nft-marketplace/mail"
	"nft-marketplace/pkg/constants"
	"nft-marketplace/pkg/logger"
	"nft-marketplace/pkg/utils"

	"github.com/lib/pq"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(svc *services.UserService) *UserHandler {
	return &UserHandler{userService: svc}
}

// CreateUser godoc
// @Summary      Create User
// @Description  Create a new user with roles
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        request body models.UserCreateRequest true "User request"
// @Success      200 {object} utils.ResponseBody{Data=models.Operator}
// @Failure      400 {object} utils.ErrorResponseBody
// @Router       /users [post]
// @Security     BearerAuth
func (h *UserHandler) CreateUser(c *gin.Context) {
	logger.Info("<--------CreateUser starts-------->")
	defer logger.Info("<--------CreateUser ends---------->")
	conUser := c.MustGet(constants.UserInfoContextKey).(*models.UserInfo)
	logger.Info("logged in user", zap.String("user", conUser.EmailID), zap.String("role", conUser.UserRole))
	//val, exists := c.Get(constants.UserInfoContextKey)
	//if !exists {
	//	c.JSON(http.StatusForbidden, utils.ResponseBody{Status: constants.StatusFailure, Code: http.StatusForbidden, Message: "userinfo missing", Data: nil})
	//	c.Abort()
	//	return
	//}
	//
	//userInfo, ok := val.(*models.UserInfo)
	//if !ok || userInfo == nil {
	//	c.JSON(http.StatusForbidden, utils.ResponseBody{Status: constants.StatusFailure, Code: http.StatusForbidden, Message: "invalid userinfo", Data: nil})
	//	c.Abort()
	//	return
	//}

	var req models.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("Handler: Failed to bind CreateUser request - " + err.Error())
		c.JSON(http.StatusBadRequest, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "invalid request payload",
		})
		return
	}

	// Validate required fields
	if req.Name == "" || req.Email == "" {
		logger.Error("Handler: CreateUser request missing required fields")
		c.JSON(http.StatusBadRequest, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "name and email are required",
		})
		return
	}

	userData := models.Operator{
		OperatorID: uuid.New(),
		Name:       req.Name,
		Email:      req.Email,
		Code:       utils.GenerateUniqueCodeNumber(),
		Status:     constants.StatusInactive,
		Roles:      pq.StringArray(req.Roles),
	}

	//for _, roleName := range req.Roles {
	//	userData.Roles = append(userData.Roles, roleName)
	//}

	var mailReq mail.EmailData
	mailReq.UserName = userData.Name
	mailReq.UserRole = "ANALYST"
	mailReq.EmailID = userData.Email

	// Sub URL only
	subURL := fmt.Sprintf("%s?email=%s&role=%s",
		constants.UserBaseUrl,
		mailReq.EmailID,
		mailReq.UserRole,
	)
	mailReq.SecureFormURL = subURL

	// send email
	mailErr := mail.SendEmail(userData.Email, constants.VerificationEmailSubject, mailReq, constants.VerificationTemplatePath)
	if mailErr != nil {
		logger.Error("Failed to send email", zap.Error(mailErr))
		c.JSON(http.StatusBadRequest, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "Failed to send email",
		})
		return
	}

	userData.EmailSent = true

	if err := h.userService.CreateUser(c.Request.Context(), &userData); err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponseBody{Status: constants.StatusFailure, Code: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseBody{Status: constants.StatusSuccess, Code: http.StatusOK, Message: "user created successfully", Data: req})
}

// GetUserByID godoc
// @Summary Get User by ID
// @Description Fetch a single user by its user_id
// @Tags User
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} utils.ResponseBody{Data=models.Operator}
// @Failure 400 {object} utils.ErrorResponseBody
// @Failure 404 {object} utils.ErrorResponseBody
// @Failure 500 {object} utils.ErrorResponseBody
// @Router /users/{user_id} [get]
// @Security     BearerAuth
func (h *UserHandler) GetUserByID(c *gin.Context) {
	logger.Info("GetUserByID handler started")
	defer logger.Info("GetUserByID handler ended")

	id := c.Param("user_id")
	if id == "" {
		c.JSON(http.StatusBadRequest, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "user_id is required",
		})
		return
	}

	user, err := h.userService.GetUserByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, utils.ErrorResponseBody{
				Status:  constants.StatusFailure,
				Code:    http.StatusNotFound,
				Message: "user not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusInternalServerError,
			Message: "failed to fetch user",
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseBody{
		Status:  constants.StatusSuccess,
		Code:    http.StatusOK,
		Message: "user fetched successfully",
		Data:    user,
	})
}

// UpdateUserRoles godoc
// @Summary      Update User Roles
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        id path string true "User ID"
// @Param        request body models.UserUpdateRequest true "Roles"
// @Success      200 {object} utils.ResponseBody
// @Failure      400 {object} utils.ErrorResponseBody
// @Router       /users/{id} [patch]
// @Security     BearerAuth
func (h *UserHandler) UpdateUserRoles(c *gin.Context) {
	logger.Info("Handler: UpdateUserRoles started")
	defer logger.Info("Handler: UpdateUserRoles ended")

	id := c.Param("id")
	userID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "invalid user id",
		})
		return
	}

	var roles models.UserUpdateRequest
	if err := c.ShouldBindJSON(&roles); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "invalid roles payload",
		})
		return
	}

	if err := h.userService.UpdateUserRoles(c.Request.Context(), userID, roles); err != nil {
		logger.Info("Handler: UpdateUserRoles service failed - " + err.Error())
		c.JSON(http.StatusInternalServerError, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseBody{
		Status:  constants.StatusSuccess,
		Code:    http.StatusOK,
		Message: "roles updated successfully",
	})
}

// DeleteUser godoc
// @Summary      Soft Delete User
// @Tags         User
// @Param        id path string true "User ID"
// @Success      200 {object} utils.ResponseBody
// @Failure      400 {object} utils.ErrorResponseBody
// @Router       /users/{id} [delete]
// @Security     BearerAuth
func (h *UserHandler) DeleteUser(c *gin.Context) {
	logger.Info("Handler: DeleteUser started")
	defer logger.Info("Handler: DeleteUser ended")

	id := c.Param("id")
	userID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "invalid user id",
		})
		return
	}

	if err := h.userService.SoftDeleteUser(c.Request.Context(), userID); err != nil {
		logger.Info("Handler: DeleteUser service failed - " + err.Error())
		c.JSON(http.StatusInternalServerError, utils.ErrorResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseBody{
		Status:  constants.StatusSuccess,
		Code:    http.StatusOK,
		Message: "user deleted successfully",
	})
}

// ListUsers godoc
// @Summary      List Users (paginated)
// @Description  Fetch users with pagination, search, filters, and sorting
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        request body models.GenericQueryRequest true "Pagination & Filter"
// @Success      200 {object} utils.ResponseBody{Data=models.PaginationResponse}
// @Failure      400 {object} utils.ErrorResponseBody
// @Failure      500 {object} utils.ErrorResponseBody
// @Router       /users/list [post]
// @Security     BearerAuth
func (h *UserHandler) ListUsers(c *gin.Context) {
	logger.Info("UserHandler: ListUsers handler started")
	defer logger.Info("UserHandler: ListUsers handler ended")

	var req models.GenericQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error("UserHandler: invalid request", zap.Error(err))
		c.JSON(http.StatusBadRequest, utils.ResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusBadRequest,
			Message: "invalid request payload",
		})
		return
	}

	resp, err := h.userService.ListUsers(c.Request.Context(), req)
	if err != nil {
		logger.Error("UserHandler: service failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseBody{
			Status:  constants.StatusFailure,
			Code:    http.StatusInternalServerError,
			Message: "failed to fetch users",
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseBody{
		Status:  constants.StatusSuccess,
		Code:    http.StatusOK,
		Message: "users fetched successfully",
		Data:    resp,
	})
}
