package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/Kariqs/fishing-flies-api/models"
	"github.com/Kariqs/fishing-flies-api/services"
	"github.com/Kariqs/fishing-flies-api/utils"
	"github.com/gin-gonic/gin"
)

type FlyHandler struct {
	Service *services.FlyService
}

func NewFlyHandler(service *services.FlyService) *FlyHandler {
	return &FlyHandler{Service: service}
}

func (h *FlyHandler) CreateFly(c *gin.Context) {
	var input models.Fly

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "failed to parse form",
			"details": err.Error(),
		})
		return
	}

	input.Name = c.PostForm("name")
	input.Description = c.PostForm("description")
	input.Price = c.PostForm("price")
	input.HookSize = c.PostForm("hookSize")
	input.Color = c.PostForm("color")
	input.HookType = c.PostForm("hookType")

	categoryID, err := strconv.Atoi(c.PostForm("categoryId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid categoryId"})
		return
	}
	input.CategoryID = uint(categoryID)

	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "image is required",
			"details": err.Error(),
		})
		return
	}
	defer file.Close()

	imageURL, err := utils.UploadFile(context.Background(), "fishing-flies", header.Filename, file)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to upload image",
		})
		return
	}

	input.ImageUrl = imageURL

	err = h.Service.CreateFly(&input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create fly",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Fly created successfully"})
}

func (h *FlyHandler) GetFlies(c *gin.Context) {
	flies, err := h.Service.GetFlies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch flies",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"flies": flies})
}
