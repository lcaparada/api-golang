package controllers

import (
	"api-golang/models"
	usecases "api-golang/useCases"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type productController struct {
	productUseCase usecases.ProductUseCase
}

func NewProductController(usecase usecases.ProductUseCase) productController {
	return productController{
		productUseCase: usecase,
	}
}

func (p *productController) GetProducts(ctx *gin.Context) {
	products, err := p.productUseCase.GetProducts()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
	}

	ctx.JSON(http.StatusOK, products)
}

func (p *productController) CreateProduct(ctx *gin.Context) {
	var product models.Product

	err := ctx.BindJSON(&product)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}
	insertedProduct, err := p.productUseCase.CreateProduct(product)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
	}
	ctx.JSON(http.StatusCreated, insertedProduct)
}

func (p *productController) GetProductById(ctx *gin.Context) {

	id := ctx.Param("productId")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, models.Response{
			Message: "Product id is mandatory",
		})
		return
	}

	productId, err := strconv.Atoi(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, models.Response{
			Message: "Product id is need to be a number",
		})
		return
	}

	product, err := p.productUseCase.GetProductById(productId)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	if product == nil {
		ctx.JSON(http.StatusNotFound, models.Response{
			Message: "Product not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, product)
}

func (p *productController) DeleteProductById(ctx *gin.Context) {

	id := ctx.Param("productId")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, models.Response{
			Message: "Product id is mandatory",
		})
		return
	}

	productId, err := strconv.Atoi(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, models.Response{
			Message: "Product id is need to be a number",
		})
		return
	}

	product, err := p.productUseCase.DeleteProductById(productId)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	if product == nil {
		ctx.JSON(http.StatusNotFound, models.Response{
			Message: "Product not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, product)
}

func (p *productController) UpdateProductById(ctx *gin.Context) {
	var _product models.Product

	id := ctx.Param("productId")

	err := ctx.BindJSON(&_product)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}

	if id == "" {
		ctx.JSON(http.StatusBadRequest, models.Response{
			Message: "Product id is mandatory",
		})
		return
	}

	productId, err := strconv.Atoi(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, models.Response{
			Message: "Product id is need to be a number",
		})
		return
	}

	product, err := p.productUseCase.UpdateProductById(productId, _product)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	if product == nil {
		ctx.JSON(http.StatusNotFound, models.Response{
			Message: "Product not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, product)
}
