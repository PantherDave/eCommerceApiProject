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
				mock.ExpectExec(`UPDATE products SET name=?, image=?, category=?, description=?, rating=?, num_reviews=?, price=?, count_in_stock=?, updated_at=? WHERE id=?`).WithArgs(updated_product.Name, updated_product.Image, updated_product.Category, updated_product.Description, updated_product.Rating, updated_product.NumReviews, updated_product.Price, updated_product.CountInStock, updated_product.UpdatedAt, updated_product.ID).WillReturnResult(sqlmock.NewResult(1, 1))
				got_product, err := st.UpdateProduct(context.Background(), updated_product)
				require.NoError(t, err)
				require.NotNil(t, got_product)
				require.Equal(t, updated_product.Name, got_product.Name)
			},
		},
		{
			name: "error updating product",

			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`UPDATE products SET name=?, image=?, category=?, description=?, rating=?, num_reviews=?, price=?, count_in_stock=?, updated_at=? WHERE id=?`).WithArgs(updated_product.Name, updated_product.Image, updated_product.Category, updated_product.Description, updated_product.Rating, updated_product.NumReviews, updated_product.Price, updated_product.CountInStock, updated_product.UpdatedAt, updated_product.ID).WillReturnError(fmt.Errorf("error updating product"))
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

func TestCreateOrder(t *testing.T) {
	order := &Order{
		Items: []OrderItem{
			{
				Name:      "Test Product",
				Quantity:  2,
				Image:     "test.jpg",
				Price:     19.99,
				ProductID: 1,
			},
		},
		PaymentMethod: "Credit Card",
		TaxPrice:      1.50,
		ShippingPrice: 5.00,
		TotalPrice:    46.48,
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO orders (payment_method, tax_price, shipping_price, total_price) VALUES (?, ?, ?, ?)`).WillReturnResult(sqlmock.NewResult(1, 1))
				created_order, err := st.CreateOrder(context.Background(), order)
				require.NoError(t, err)
				require.NotNil(t, created_order)
				require.Equal(t, int64(1), created_order.ID)
			},
		},
		{
			name: "error inserting order",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec(`INSERT INTO orders (payment_method, tax_price, shipping_price, total_price) VALUES (?, ?, ?, ?)`).WillReturnError(fmt.Errorf("error inserting order"))
				created_order, err := st.CreateOrder(context.Background(), order)
				require.Error(t, err)
				require.Nil(t, created_order)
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

func TestGetOrder(t *testing.T) {
	order := &Order{
		ID:            1,
		PaymentMethod: "Credit Card",
		TaxPrice:      1.50,
		ShippingPrice: 5.00,
		TotalPrice:    46.48,
		Items: []OrderItem{
			{
				ID:        1,
				Name:      "Test Product",
				Quantity:  2,
				Image:     "test.jpg",
				Price:     19.99,
				ProductID: 1,
				OrderID:   1,
			},
		},
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				orderRows := sqlmock.NewRows([]string{"id", "payment_method", "tax_price", "shipping_price", "total_price"}).AddRow(order.ID, order.PaymentMethod, order.TaxPrice, order.ShippingPrice, order.TotalPrice)
				mock.ExpectQuery("SELECT * FROM orders WHERE id = ?").WithArgs(order.ID).WillReturnRows(orderRows)
				orderItemRows := sqlmock.NewRows([]string{"id", "name", "quantity", "image", "price", "product_id", "order_id"}).AddRow(order.Items[0].ID, order.Items[0].Name, order.Items[0].Quantity, order.Items[0].Image, order.Items[0].Price, order.Items[0].ProductID, order.Items[0].OrderID)
				mock.ExpectQuery("SELECT * FROM order_items WHERE order_id = ?").WithArgs(order.ID).WillReturnRows(orderItemRows)
				got_order, err := st.GetOrder(context.Background(), order.ID)
				require.NoError(t, err)
				require.NotNil(t, got_order)
				require.Equal(t, order.ID, got_order.ID)
				require.Equal(t, order.PaymentMethod, got_order.PaymentMethod)
				require.Equal(t, order.TaxPrice, got_order.TaxPrice)
				require.Equal(t, order.ShippingPrice, got_order.ShippingPrice)
				require.Equal(t, order.TotalPrice, got_order.TotalPrice)
				require.Len(t, got_order.Items, len(order.Items))
				require.Equal(t, order.Items[0].ID, got_order.Items[0].ID)
				require.Equal(t, order.Items[0].Name, got_order.Items[0].Name)
				require.Equal(t, order.Items[0].Quantity, got_order.Items[0].Quantity)
				require.Equal(t, order.Items[0].Image, got_order.Items[0].Image)
				require.Equal(t, order.Items[0].Price, got_order.Items[0].Price)
				require.Equal(t, order.Items[0].ProductID, got_order.Items[0].ProductID)
				require.Equal(t, order.Items[0].OrderID, got_order.Items[0].OrderID)
			},
		},
		{
			name: "error getting order by ID",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT * FROM orders WHERE id = ?").WithArgs(order.ID).WillReturnError(fmt.Errorf("error getting order by ID"))
				got_order, err := st.GetOrder(context.Background(), order.ID)
				require.Error(t, err)
				require.Nil(t, got_order)
			},
		},
		{
			name: "error getting order items",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				orderRows := sqlmock.NewRows([]string{"id", "payment_method", "tax_price", "shipping_price", "total_price"}).AddRow(order.ID, order.PaymentMethod, order.TaxPrice, order.ShippingPrice, order.TotalPrice)
				mock.ExpectQuery("SELECT * FROM orders WHERE id = ?").WithArgs(order.ID).WillReturnRows(orderRows)
				mock.ExpectQuery("SELECT * FROM order_items WHERE order_id = ?").WithArgs(order.ID).WillReturnError(fmt.Errorf("error getting order items"))
				got_order, err := st.GetOrder(context.Background(), order.ID)
				require.Error(t, err)
				require.Nil(t, got_order)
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

func TestGetOrderStatusByID(t *testing.T) {
	order := &Order{
		ID:            1,
		PaymentMethod: "Credit Card",
		TaxPrice:      1.50,
		ShippingPrice: 5.00,
		TotalPrice:    46.48,
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				orderRows := sqlmock.NewRows([]string{"id", "payment_method", "tax_price", "shipping_price", "total_price"}).AddRow(order.ID, order.PaymentMethod, order.TaxPrice, order.ShippingPrice, order.TotalPrice)
				mock.ExpectQuery("SELECT * FROM orders WHERE id = ?").WithArgs(order.ID).WillReturnRows(orderRows)
				got_order, err := st.GetOrderStatusByID(context.Background(), order.ID)
				require.NoError(t, err)
				require.NotNil(t, got_order)
				require.Equal(t, order.ID, got_order.ID)
				require.Equal(t, order.PaymentMethod, got_order.PaymentMethod)
				require.Equal(t, order.TaxPrice, got_order.TaxPrice)
				require.Equal(t, order.ShippingPrice, got_order.ShippingPrice)
				require.Equal(t, order.TotalPrice, got_order.TotalPrice)
			},
		},
		{
			name: "error getting order by ID",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT * FROM orders WHERE id = ?").WithArgs(order.ID).WillReturnError(fmt.Errorf("error getting order by ID"))
				got_order, err := st.GetOrderStatusByID(context.Background(), order.ID)
				require.Error(t, err)
				require.Nil(t, got_order)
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

func TestListOrders(t *testing.T) {
	orders := []*Order{
		{
			ID:            1,
			PaymentMethod: "Credit Card",
			TaxPrice:      1.50,
			ShippingPrice: 5.00,
			TotalPrice:    46.48,
			Items: []OrderItem{
				{
					ID:        1,
					Name:      "Test Product",
					Quantity:  2,
					Image:     "test.jpg",
					Price:     19.99,
					ProductID: 1,
					OrderID:   1,
				},
			},
		},
		{
			ID:            2,
			PaymentMethod: "PayPal",
			TaxPrice:      2.00,
			ShippingPrice: 10.00,
			TotalPrice:    100.00,
			Items: []OrderItem{
				{
					ID:        2,
					Name:      "Test Product 2",
					Quantity:  1,
					Image:     "test2.jpg",
					Price:     99.00,
					ProductID: 2,
					OrderID:   2,
				},
			},
		},
	}

	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				orderRows := sqlmock.NewRows([]string{"id", "payment_method", "tax_price", "shipping_price", "total_price"})
				for _, o := range orders {
					orderRows.AddRow(o.ID, o.PaymentMethod, o.TaxPrice, o.ShippingPrice, o.TotalPrice)
				}
				mock.ExpectQuery("SELECT * FROM orders").WillReturnRows(orderRows)
				for _, o := range orders {
					orderItemRows := sqlmock.NewRows([]string{"id", "name", "quantity", "image", "price", "product_id", "order_id"})
					for _, oi := range o.Items {
						orderItemRows.AddRow(oi.ID, oi.Name, oi.Quantity, oi.Image, oi.Price, oi.ProductID, oi.OrderID)
					}
					mock.ExpectQuery("SELECT * FROM order_items WHERE order_id = ?").WithArgs(o.ID).WillReturnRows(orderItemRows)
				}
				got_orders, err := st.ListOrders(context.Background())
				require.NoError(t, err)
				require.NotNil(t, got_orders)
				require.Len(t, got_orders, len(orders))
				for i, o := range orders {
					require.Equal(t, o.ID, got_orders[i].ID)
					require.Equal(t, o.PaymentMethod, got_orders[i].PaymentMethod)
					require.Equal(t, o.TaxPrice, got_orders[i].TaxPrice)
					require.Equal(t, o.ShippingPrice, got_orders[i].ShippingPrice)
					require.Equal(t, o.TotalPrice, got_orders[i].TotalPrice)
					require.Len(t, got_orders[i].Items, len(o.Items))
					for j, oi := range o.Items {
						require.Equal(t, oi.ID, got_orders[i].Items[j].ID)
						require.Equal(t, oi.Name, got_orders[i].Items[j].Name)
						require.Equal(t, oi.Quantity, got_orders[i].Items[j].Quantity)
						require.Equal(t, oi.Image, got_orders[i].Items[j].Image)
						require.Equal(t, oi.Price, got_orders[i].Items[j].Price)
						require.Equal(t, oi.ProductID, got_orders[i].Items[j].ProductID)
						require.Equal(t, oi.OrderID, got_orders[i].Items[j].OrderID)
					}
				}
			},
		},
		{
			name: "error listing orders",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT * FROM orders").WillReturnError(fmt.Errorf("error listing orders"))
				got_orders, err := st.ListOrders(context.Background())
				require.Error(t, err)
				require.Nil(t, got_orders)
			},
		},
		{
			name: "error listing order items",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				orderRows := sqlmock.NewRows([]string{"id", "payment_method", "tax_price", "shipping_price", "total_price"})
				for _, o := range orders {
					orderRows.AddRow(o.ID, o.PaymentMethod, o.TaxPrice, o.ShippingPrice, o.TotalPrice)
				}
				mock.ExpectQuery("SELECT * FROM orders").WillReturnRows(orderRows)
				for _, o := range orders {
					mock.ExpectQuery("SELECT * FROM order_items WHERE order_id = ?").WithArgs(o.ID).WillReturnError(fmt.Errorf("error listing order items"))
				}
				got_orders, err := st.ListOrders(context.Background())
				require.Error(t, err)
				require.Nil(t, got_orders)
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

func TestDeleteOrder(t *testing.T) {
	orderID := int64(1)
	test_cases := []struct {
		name string
		test func(*testing.T, *MySQLStorer, sqlmock.Sqlmock)
	}{
		{
			name: "success",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec("DELETE FROM orders WHERE id = ?").WithArgs(orderID).WillReturnResult(sqlmock.NewResult(1, 1))
				err := st.DeleteOrder(context.Background(), orderID)
				require.NoError(t, err)
			},
		},
		{
			name: "error deleting order",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec("DELETE FROM orders WHERE id = ?").WithArgs(orderID).WillReturnError(fmt.Errorf("error deleting order"))
				err := st.DeleteOrder(context.Background(), orderID)
				require.Error(t, err)
			},
		},
		{
			name: "order not found",
			test: func(t *testing.T, st *MySQLStorer, mock sqlmock.Sqlmock) {
				mock.ExpectExec("DELETE FROM orders WHERE id = ?").WithArgs(orderID).WillReturnError(fmt.Errorf("no order found with ID"))
				err := st.DeleteOrder(context.Background(), orderID)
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
