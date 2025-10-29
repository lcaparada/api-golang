package repositories

import (
	"api-golang/models"
	"database/sql"
	"fmt"
)

type ProductRepository struct {
	connection *sql.DB
}

func NewProductRepository(connection *sql.DB) ProductRepository {
	return ProductRepository{
		connection: connection,
	}
}

func (pr *ProductRepository) GetProducts() ([]models.Product, error) {
	query := "SELECT id, product_name, price FROM product"
	rows, err := pr.connection.Query(query)

	if err != nil {
		fmt.Println(err)
		return []models.Product{}, err
	}

	var productList []models.Product
	var productObj models.Product

	for rows.Next() {
		err = rows.Scan(
			&productObj.ID,
			&productObj.Name,
			&productObj.Price,
		)

		if err != nil {
			fmt.Println(err)
			return []models.Product{}, err
		}

		productList = append(productList, productObj)
	}

	rows.Close()

	return productList, nil
}

func (pr *ProductRepository) CreateProduct(product models.Product) (int, error) {

	var id int
	query, err := pr.connection.Prepare("INSERT INTO product" +
		"(product_name, price)" +
		" VALUES ($1, $2) RETURNING id")

	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	err = query.QueryRow(product.Name, product.Price).Scan(&id)

	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	query.Close()

	return id, nil
}

func (pr *ProductRepository) GetProductById(product_id int) (*models.Product, error) {
	query, err := pr.connection.Prepare("SELECT * FROM product where id = $1")

	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	var product models.Product

	err = query.QueryRow(product_id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	query.Close()

	return &product, nil
}

func (pr *ProductRepository) DeleteProductById(product_id int) (*models.Product, error) {
	product, err := pr.GetProductById(product_id)

	if err != nil {
		fmt.Println("Error fetching product:", err)
		return nil, err
	}

	if product == nil {
		fmt.Println("Product not found")
		return nil, nil
	}

	query, err := pr.connection.Prepare("DELETE FROM product WHERE id = $1")

	if err != nil {
		fmt.Println("Error preparing delete query:", err)
		return nil, err
	}

	_, err = query.Exec(product_id)

	if err != nil {
		fmt.Println("Error executing delete:", err)
		return nil, err
	}

	query.Close()

	return product, nil
}

func (pr *ProductRepository) UpdateProductById(product_id int, _product models.Product) (*models.Product, error) {
	product, err := pr.GetProductById(product_id)

	if err != nil {
		fmt.Println("Error fetching product:", err)
		return nil, err
	}

	if product == nil {
		fmt.Println("Product not found")
		return nil, nil
	}

	query, err := pr.connection.Prepare("UPDATE product " +
		"SET price = $1, product_name = $2 " +
		"WHERE id = $3")

	if err != nil {
		fmt.Println("Error preparing update query:", err)
		return nil, err
	}

	_, err = query.Exec(_product.Price, _product.Name, product_id)

	if err != nil {
		fmt.Println("Error executing update:", err)
		return nil, err
	}

	product.Name = _product.Name
	product.Price = _product.Price

	query.Close()

	return product, nil
}
