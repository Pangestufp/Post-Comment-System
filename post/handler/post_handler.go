package handler

import (
	"net/http"
	"path/filepath"
	"post/dto"
	"post/errorhandler"
	"post/helper"
	"post/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type postHandler struct {
	service service.PostService
}

func NewPostHandler(s service.PostService) *postHandler {
	return &postHandler{
		service: s,
	}
}

func (h *postHandler) Create(c *gin.Context) {
	var req dto.PostRequest

	if err := c.ShouldBind(&req); err != nil {
		errorhandler.ErrorHandler(c, &errorhandler.BadRequestError{Message: err.Error()})
		return
	}

	if len(req.PostText) > 100 {
		errorhandler.ErrorHandler(c, &errorhandler.BadRequestError{Message: "Text anda melebihi 100 karakter"})
		return
	}
	userID := c.GetHeader("X-User-ID")
	name := c.GetHeader("X-User-Name")

	if userID == "" || name == "" {
		errorhandler.ErrorHandler(c, &errorhandler.UnauthorizedError{Message: "Unauthorized"})
		return
	}

	var fileNames []string
	for _, file := range req.Pictures {
		f, err := file.Open()
		if err != nil {
			continue
		}
		defer f.Close()

		ext := filepath.Ext(file.Filename)
		newName := uuid.New().String() + ext

		path, err := helper.UploadFile(f, newName)
		if err != nil {
			continue
		}

		fileNames = append(fileNames, path)
	}

	if err := h.service.CreatePost(req, fileNames, userID, name); err != nil {
		errorhandler.ErrorHandler(c, err)
		return
	}

	c.JSON(http.StatusCreated, helper.BuildResponse(dto.ResponseParam{
		StatusCode: http.StatusCreated,
		Message:    "success create post",
	}))
}

func (h *postHandler) GetPost(c *gin.Context) {

	idParam := c.Param("id")

	data, err := h.service.GetPostByID(idParam)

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
