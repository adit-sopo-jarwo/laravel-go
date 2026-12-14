package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestProductPages(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product)
	id := strconv.FormatInt(product.ID, 10)

	client.Get("/products").AssertOK().AssertInertia("Products/Index")
	client.Get("/products/create").AssertOK().AssertInertia("Products/Form")
	client.Get("/products/" + id).AssertOK().AssertInertia("Products/Show")
	client.Get("/products/" + id + "/edit").AssertOK().AssertInertia("Products/Form")
}

func TestProductCanBeCreatedUpdatedAndDeleted(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Post("/products", url.Values{
		"name": {"Kopi Arabika"}, "price": {"25000.00"}, "stock": {"12"},
	}).AssertStatus(302)
	client.AssertDatabaseHas("products", db.Values{"name": "Kopi Arabika", "stock": 12})

	product := client.Create(factories.Product)
	id := strconv.FormatInt(product.ID, 10)
	client.Put("/products/"+id, url.Values{
		"name": {"Kopi Robusta"}, "price": {"18000.00"}, "stock": {"5"},
	}).AssertRedirect("/products/" + id)
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "name": "Kopi Robusta", "stock": 5})

	client.Delete("/products/" + id).AssertRedirect("/products")
	client.AssertDatabaseMissing("products", db.Values{"id": product.ID})
}

func TestProductRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	client.From("/products/create").Post("/products", url.Values{
		"name": {""}, "price": {"-1.00"}, "stock": {"-2"},
	}).AssertRedirectBackWithErrors("name", "price", "stock")
	client.AssertDatabaseCount("products", 0)
}

func TestProductPriceAcceptsUpToTwoDecimalPlaces(t *testing.T) {
	client := tests.New(t)
	for _, price := range []string{"25000", "25000.5", "25000.50"} {
		client.WithoutRedirects().Post("/products", url.Values{
			"name": {"Kopi"}, "price": {price}, "stock": {"1"},
		}).AssertStatus(302)
	}
	client.AssertDatabaseCount("products", 3)

	client.From("/products/create").Post("/products", url.Values{
		"name": {"Kopi"}, "price": {"25000.555"}, "stock": {"1"},
	}).AssertRedirectBackWithErrors("price")
	client.AssertDatabaseCount("products", 3)
}
