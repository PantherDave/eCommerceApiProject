package storer

import (
	"context"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func withTestDB(t *testing.T, testFunc func(db *sqlx.DB, mock sqlmock.Sqlmock)) {
	mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("error initializing sqlmock: %v", err)
	}
	defer mockDB.Close()

	db := sqlx.NewDb(mockDB, "sqlmock")
	testFunc(db, mock)
	err = mock.ExpectationsWereMet()
}

func TestCreateProduct(t *testing.T) {
	product := &Product{
		Name:         "Test Product",
		Image:        "test.jpg",
		Category:     "Test Category",
		Description:  "This is a test product",
		Rating:       5,
		NumReviews:   10,
		Price:        19.99,
		CountInStock: 100,
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO products (name, image, category, description, rating, num_reviews, price, count_in_stock) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`).WillReturnResult(sqlmock.NewResult(1, 1))
				created_product, err := st.CreateProduct(context.Background(), product)
				require.NoError(t, err)
				require.NotNil(t, created_product)
				require.Equal(t, int64(1), created_product.ID)
			},
		},
		{
			name: "error inserting product",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO products (name, image, category, description, rating, num_reviews, price, count_in_stock) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`).WillReturnError(fmt.Errorf("error inserting product"))
				created_product, err := st.CreateProduct(context.Background(), product)
				require.Error(t, err)
				require.Nil(t, created_product)
			},
		},
		{
			name: "error getting last insert ID",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO products (name, image, category, description, rating, num_reviews, price, count_in_stock) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`).WillReturnResult(sqlmock.NewErrorResult(fmt.Errorf("error getting last insert ID")))
				created_product, err := st.CreateProduct(context.Background(), product)
				require.Error(t, err)
				require.Nil(t, created_product)
			},
		},
	}

	for _, tc := range test_cases {
		t.Run(tc.name, func(t *testing.T) {
			withTestDB(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
				st := NewMySQLStorer(db)
				tc.test(t, st, mock)
			})
		})
	}
}

func TestGetProduct(t *testing.T) {
	product := &Product{
		Name:         "Test Product",
		Image:        "test.jpg",
		Category:     "Test Category",
		Description:  "This is a test product",
		Rating:       5,
		NumReviews:   10,
		Price:        19.99,
		CountInStock: 100,
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "name", "image", "category", "description", "rating", "num_reviews", "price", "count_in_stock"}).AddRow(product.ID, product.Name, product.Image, product.Category, product.Description, product.Rating, product.NumReviews, product.Price, product.CountInStock)
				mock.ExpectQuery("SELECT * FROM products WHERE id = ?").WithArgs(product.ID).WillReturnRows(rows)
				got_product, err := st.GetProduct(context.Background(), product.ID)
				require.NoError(t, err)
				require.NotNil(t, got_product)
				require.Equal(t, product.ID, got_product.ID)
				require.Equal(t, product.Name, got_product.Name)
				require.Equal(t, product.Image, got_product.Image)
				require.Equal(t, product.Category, got_product.Category)
				require.Equal(t, product.Description, got_product.Description)
				require.Equal(t, product.Rating, got_product.Rating)
				require.Equal(t, product.NumReviews, got_product.NumReviews)
				require.Equal(t, product.Price, got_product.Price)
				require.Equal(t, product.CountInStock, got_product.CountInStock)
			},
		},
		{
			name: "error getting product by ID",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT * FROM products WHERE id = ?").WithArgs(product.ID).WillReturnError(fmt.Errorf("error getting product by ID"))
				got_product, err := st.GetProduct(context.Background(), product.ID)
				require.Error(t, err)
				require.Nil(t, got_product)
			},
		},
	}

	for _, tc := range test_cases {
		t.Run(tc.name, func(t *testing.T) {
			withTestDB(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
				st := NewMySQLStorer(db)
				tc.test(t, st, mock)
			})
		})
	}
}

func TestListProducts(t *testing.T) {
	products := []*Product{
		{
			ID:           1,
			Name:         "Test Product 1",
			Image:        "test1.jpg",
			Category:     "Test Category",
			Description:  "This is a test product 1",
			Rating:       5,
			NumReviews:   10,
			Price:        19.99,
			CountInStock: 100,
		},
		{
			ID:           2,
			Name:         "Test Product 2",
			Image:        "test2.jpg",
			Category:     "Test Category",
			Description:  "This is a test product 2",
			Rating:       4,
			NumReviews:   5,
			Price:        29.99,
			CountInStock: 50,
		},
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "name", "image", "category", "description", "rating", "num_reviews", "price", "count_in_stock"})
				for _, p := range products {
					rows.AddRow(p.ID, p.Name, p.Image, p.Category, p.Description, p.Rating, p.NumReviews, p.Price, p.CountInStock)
				}
				mock.ExpectQuery("SELECT * FROM products").WillReturnRows(rows)
				got_products, err := st.ListProducts(context.Background())
				require.NoError(t, err)
				require.NotNil(t, got_products)
				require.Len(t, got_products, len(products))
				for i, p := range products {
					require.Equal(t, p.ID, got_products[i].ID)
					require.Equal(t, p.Name, got_products[i].Name)
					require.Equal(t, p.Image, got_products[i].Image)
					require.Equal(t, p.Category, got_products[i].Category)
					require.Equal(t, p.Description, got_products[i].Description)
					require.Equal(t, p.Rating, got_products[i].Rating)
					require.Equal(t, p.NumReviews, got_products[i].NumReviews)
					require.Equal(t, p.Price, got_products[i].Price)
					require.Equal(t, p.CountInStock, got_products[i].CountInStock)
				}
			},
		},
		{
			name: "error listing products",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT * FROM products").WillReturnError(fmt.Errorf("error listing products"))
				got_products, err := st.ListProducts(context.Background())
				require.Error(t, err)
				require.Nil(t, got_products)
			},
		},
	}
	for _, tc := range test_cases {
		t.Run(tc.name, func(t *testing.T) {
			withTestDB(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
				st := NewMySQLStorer(db)
				tc.test(t, st, mock)
			})
		})
	}
}

func TestUpdateProduct(t *testing.T) {
	product := &Product{
		ID:           1,
		Name:         "Test Product",
		Image:        "test.jpg",
		Category:     "Test Category",
		Description:  "This is a test product",
		Rating:       5,
		NumReviews:   10,
		Price:        19.99,
		CountInStock: 100,
	}
	updated_product := &Product{
		ID:           1,
		Name:         "Updated Test Product",
		Image:        "test.jpg",
		Category:     "Test Category",
		Description:  "This is an test product",
		Rating:       5,
		NumReviews:   10,
		Price:        19.99,
		CountInStock: 100,
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO products (name, image, category, description, rating, num_reviews, price, count_in_stock) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`).WillReturnResult(sqlmock.NewResult(1, 1))
				created_product, err := st.CreateProduct(context.Background(), product)
				require.NoError(t, err)
				require.NotNil(t, created_product)
				require.Equal(t, int64(1), created_product.ID)
				mock.ExpectExec(`UPDATE products SET name=?, image=?, category=?, description=?, rating=?, num_reviews=?, price=?, count_in_stock=? WHERE id=?`).WithArgs(updated_product.Name, updated_product.Image, updated_product.Category, updated_product.Description, updated_product.Rating, updated_product.NumReviews, updated_product.Price, updated_product.CountInStock, updated_product.ID).WillReturnResult(sqlmock.NewResult(1, 1))
				got_product, err := st.UpdateProduct(context.Background(), updated_product)
				require.NoError(t, err)
				require.NotNil(t, got_product)
				require.Equal(t, updated_product.Name, got_product.Name)
			},
		},
		{
			name: "error updating product",

			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`UPDATE products SET name=?, image=?, category=?, description=?, rating=?, num_reviews=?, price=?, count_in_stock=? WHERE id=?`).WithArgs(updated_product.Name, updated_product.Image, updated_product.Category, updated_product.Description, updated_product.Rating, updated_product.NumReviews, updated_product.Price, updated_product.CountInStock, updated_product.ID).WillReturnError(fmt.Errorf("error updating product"))
				got_product, err := st.UpdateProduct(context.Background(), updated_product)
				require.Error(t, err)
				require.Nil(t, got_product)
			},
		},
	}
	for _, tc := range test_cases {
		t.Run(tc.name, func(t *testing.T) {
			withTestDB(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
				st := NewMySQLStorer(db)
				tc.test(t, st, mock)
			})
		})
	}
}

func TestDeleteProduct(t *testing.T) {
	productID := int64(1)
	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec("DELETE FROM products WHERE id = ?").WithArgs(productID).WillReturnResult(sqlmock.NewResult(1, 1))
				err := st.DeleteProduct(context.Background(), productID)
				require.NoError(t, err)
			},
		},
		{
			name: "error deleting product",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec("DELETE FROM products WHERE id = ?").WithArgs(productID).WillReturnError(fmt.Errorf("error deleting product"))
				err := st.DeleteProduct(context.Background(), productID)
				require.Error(t, err)
			},
		},
		{
			name: "product not found",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec("DELETE FROM products WHERE id = ?").WithArgs(productID).WillReturnError(fmt.Errorf("no product found with ID"))
				err := st.DeleteProduct(context.Background(), productID)
				require.Error(t, err)
			},
		},
	}
	for _, tc := range test_cases {
		t.Run(tc.name, func(t *testing.T) {
			withTestDB(t, func(db *sqlx.DB, mock sqlmock.Sqlmock) {
				st := NewMySQLStorer(db)
				tc.test(t, st, mock)
			})
		})
	}
}
