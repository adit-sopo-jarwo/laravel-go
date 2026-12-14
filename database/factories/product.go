package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		Name:  fake.Sentence(),
		Price: numeric.MustParse("19900.00"),
		Stock: 10,
	}
})
