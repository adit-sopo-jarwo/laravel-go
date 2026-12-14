package products

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ProductInput struct {
	Name  string          `json:"name"`
	Price numeric.Decimal `json:"price"`
	Stock int             `json:"stock"`
}

func (f *ProductInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Price, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0)),
		rule.Field(&f.Stock, rule.Required, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Products/Index", inertia.Props{"products": products})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Products/Form", inertia.Props{"product": nil})
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[ProductInput]()
	if err != nil {
		return web.Fail(err)
	}
	product := models.Product{Name: input.Name, Price: input.Price, Stock: input.Stock}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("products.show", "product", product.ID)
}

func Show(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Products/Show", inertia.Props{"product": product})
}

func Edit(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Products/Form", inertia.Props{"product": product})
}

func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[ProductInput]()
	if err != nil {
		return web.Fail(err)
	}
	product.Name, product.Price, product.Stock = input.Name, input.Price, input.Stock
	if err := model.Save(r, &product); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("products.show", "product", product.ID)
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("products.index")
}
