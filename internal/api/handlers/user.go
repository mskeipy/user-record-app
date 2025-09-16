package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"net/http"
	"user-record-app/internal/api/dto/request"
	"user-record-app/internal/api/dto/response"
	"user-record-app/internal/services"
	"user-record-app/pkg/constants"
	"user-record-app/pkg/utils"
)

type UserHandler struct {
	UserService services.UserService
}

func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{UserService: userService}
}

func (u *UserHandler) Create(ctx *gin.Context) {
	var req request.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	user, err := u.UserService.Register(ctx, req)
	if err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusInternalServerError)
		return
	}

	ctx.JSON(http.StatusCreated, response.CommonResponse{Data: user})
}

func (u *UserHandler) Get(ctx *gin.Context) {
	id := ctx.Param(constants.Id)

	user, err := u.UserService.Get(ctx, utils.StringToUUID(id))
	if err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	ctx.JSON(http.StatusOK, response.CommonResponse{
		Data: user,
	})
}

func (u *UserHandler) GetMe(ctx *gin.Context) {
	id, exists := ctx.Get(constants.TokenUserID)
	if !exists {
		utils.WriteErrorResponse(ctx, errors.New("unauthorized"), http.StatusUnauthorized)
		return
	}
	user, err := u.UserService.Get(ctx, utils.StringToUUID(id.(string)))
	if err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	ctx.JSON(http.StatusOK, response.CommonResponse{
		Data: user,
	})
}

func (u *UserHandler) Update(ctx *gin.Context) {
	var req request.UpdateUserRequest
	id := ctx.Param(constants.Id)

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	user, err := u.UserService.Update(ctx, utils.StringToUUID(id), req)
	if err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	ctx.JSON(http.StatusOK, response.CommonResponse{
		Data: user,
	})
}

func (u *UserHandler) List(ctx *gin.Context) {
	var req request.ListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	users, total, err := u.UserService.List(ctx, req)
	if err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	res := response.PaginatedResponse{
		Data:       users,
		Pagination: response.NewPagination(req.Page, req.Size, total),
	}

	ctx.JSON(http.StatusOK, response.CommonResponse{
		Data: res,
	})
}

func (u *UserHandler) Delete(ctx *gin.Context) {
	id := ctx.Param(constants.Id)

	err := u.UserService.Delete(ctx, utils.StringToUUID(id))
	if err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	ctx.JSON(http.StatusOK, response.CommonResponse{
		Data: nil,
	})
}
