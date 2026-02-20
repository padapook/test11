package route

import (
	"test11/internal/product/controller"

	"github.com/gin-gonic/gin"
)

func RegisterProductRoutes(router gin.IRouter, c *controller.ProductController) {
	router.POST("/product", c.CreateProduct)
	router.PATCH("/product/:id", c.PatchProduct)
	router.GET("/product/:id", c.GetProduct)
}
