package handler

import (
	"comment/client"
	"comment/dto"
	"comment/errorhandler"
	"comment/helper"
	"comment/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type commentHandler struct {
	service    service.CommentService
	postClient *client.PostServiceClient
}

func NewCommentHandler(s service.CommentService, p *client.PostServiceClient) *commentHandler {
	return &commentHandler{
		service:    s,
		postClient: p,
	}
}

func (h *commentHandler) Create(c *gin.Context) {
	var req dto.CommentRequest

	idParam := c.Param("id")

	if !h.postClient.ValidatePost(idParam) {
		errorhandler.ErrorHandler(c, &errorhandler.NotFoundError{Message: "Postingan tidak valid"})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errorhandler.ErrorHandler(c, &errorhandler.BadRequestError{Message: err.Error()})
		return
	}

	if len(req.CommentText) > 100 {
		errorhandler.ErrorHandler(c, &errorhandler.BadRequestError{Message: "Text anda melebihi 100 karakter"})
		return
	}
	userID := c.GetHeader("X-User-ID")
	name := c.GetHeader("X-User-Name")

	if userID == "" || name == "" {
		errorhandler.ErrorHandler(c, &errorhandler.UnauthorizedError{Message: "Unauthorized"})
		return
	}

	if err := h.service.CreateComment(req, idParam, userID, name); err != nil {
		errorhandler.ErrorHandler(c, err)
		return
	}

	c.JSON(http.StatusCreated, helper.BuildResponse(dto.ResponseParam{
		StatusCode: http.StatusCreated,
		Message:    "success create comment",
	}))
}

func (h *commentHandler) GetComment(c *gin.Context) {

	idParam := c.Param("id")

	data, err := h.service.GetCommentByPostID(idParam)

	if err != nil {
		errorhandler.ErrorHandler(c, err)
		return
	}

	c.JSON(http.StatusOK, helper.BuildResponse(dto.ResponseParam{
		StatusCode: http.StatusOK,
		Message:    "success get data",
		Data:       data,
	}))

}
