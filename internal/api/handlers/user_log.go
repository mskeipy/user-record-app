package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"user-record-app/internal/api/dto/request"
	"user-record-app/internal/api/dto/response"
	"user-record-app/internal/services"
	"user-record-app/pkg/utils"
)

type UserLogHandler struct {
	UserLogService services.UserLogService
}

func NewUserLog(userLogService services.UserLogService) *UserLogHandler {
	return &UserLogHandler{userLogService}
}

// List
// @Summary      List user logs
// @Description  List user logs with cursor pagination
// @Tags         user-log
// @Produce      json
// @Security     BearerAuth
// @Param        from        query     string  false  "From timestamp (RFC3339 or date)"
// @Param        to          query     string  false  "To timestamp"
// @Param        limit       query     int     false  "Limit"
// @Param        asc         query     bool    false  "Ascending order"
// @Param        event       query     string  false  "Event filter"
// @Param        page_token  query     string  false  "Page token"
// @Success      200         {object}  response.CommonResponse
// @Failure      400         {object}  response.CommonResponse
// @Router       /user-log [get]
func (ul *UserLogHandler) List(ctx *gin.Context) {
	var req request.ListRequestOptions
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	users, nextToken, err := ul.UserLogService.List(ctx, req)
	if err != nil {
		utils.WriteErrorResponse(ctx, err, http.StatusBadRequest)
		return
	}

	res := response.CursorPaginatedResponse{
		Data:       users,
		Pagination: response.NewCursorPagination(req.Limit, nextToken),
	}

	ctx.JSON(http.StatusOK, response.CommonResponse{
		Data: res,
	})
}
