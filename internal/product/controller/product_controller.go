package controller

import (
	"net/http"
	"test11/internal/product/service"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Successful bool        `json:"successful"`
	ErrorCode  string      `json:"error_code"`
	Data       interface{} `json:"data"`
}

type ProductController struct {
	service service.ProductService
}

func NewProductController(s service.ProductService) *ProductController {
	return &ProductController{service: s}
}

func (c *ProductController) CreateProduct(ctx *gin.Context) {
	var req service.CreateProductRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_REQUEST_BODY",
			Data:       nil,
		})
		return
	}

	data, err := c.service.CreateProduct(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, APIResponse{
			Successful: false,
			ErrorCode:  "INTERNAL_SERVER_ERROR",
			Data:       nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, APIResponse{
		Successful: true,
		ErrorCode:  "",
		Data:       data,
	})
}

func (c *ProductController) PatchProduct(ctx *gin.Context) {
	id := ctx.Param("id")

	var updates map[string]interface{}
	if err := ctx.ShouldBindJSON(&updates); err != nil {
		ctx.JSON(http.StatusBadRequest, APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_JSON_BODY",
			Data:       nil,
		})
		return
	}

	err := c.service.PatchProduct(id, updates)
	if err != nil {
		if err.Error() == "product not found" {
			ctx.JSON(http.StatusNotFound, APIResponse{
				Successful: false,
				ErrorCode:  "PRODUCT_NOT_FOUND",
				Data:       nil,
			})
			return
		}

		ctx.JSON(http.StatusBadRequest, APIResponse{
			Successful: false,
			ErrorCode:  err.Error(),
			Data:       nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, APIResponse{
		Successful: true,
		ErrorCode:  "",
		Data:       nil,
	})
}

func (c *ProductController) GetProduct(ctx *gin.Context) {
	id := ctx.Param("id")

	product, err := c.service.GetProduct(id)
	if err != nil {
		if err.Error() == "product not found" {
			ctx.JSON(http.StatusNotFound, APIResponse{
				Successful: false,
				ErrorCode:  "PRODUCT_NOT_FOUND",
				Data:       nil,
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, APIResponse{
			Successful: false,
			ErrorCode:  err.Error(),
			Data:       nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, APIResponse{
		Successful: true,
		ErrorCode:  "",
		Data:       product,
	})
}
