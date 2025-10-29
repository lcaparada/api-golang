package usecases

import (
	"api-golang/models"
	"api-golang/repositories"
)

type ProductUseCase struct {
	repository repositories.ProductRepository
}

func NewProductUseCase(repo repositories.ProductRepository) ProductUseCase {
	return ProductUseCase{
		repository: repo,
	}
}

func (pu *ProductUseCase) GetProducts() ([]models.Product, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUseCase) CreateProduct(product models.Product) (models.Product, error) {
	productId, err := pu.repository.CreateProduct(product)

	if err != nil {
		return models.Product{}, err
	}

	product.ID = productId

	return product, err
}

func (pu *ProductUseCase) GetProductById(product_id int) (*models.Product, error) {
	product, err := pu.repository.GetProductById(product_id)

	if err != nil {
		return product, err
	}

	return product, nil
}

func (pu *ProductUseCase) DeleteProductById(product_id int) (*models.Product, error) {
	product, err := pu.repository.DeleteProductById(product_id)

	if err != nil {
		return product, err
	}

	return product, nil
}

func (pu *ProductUseCase) UpdateProductById(product_id int, _product models.Product) (*models.Product, error) {
	product, err := pu.repository.UpdateProductById(product_id, _product)

	if err != nil {
		return product, err
	}

	return product, nil
}
