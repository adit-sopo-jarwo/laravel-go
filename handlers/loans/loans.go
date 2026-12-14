package loans

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreLoan struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

func (f *StoreLoan) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ProductID, rule.Required), rule.Field(&f.Quantity, rule.Required, rule.Min(1)))
}

func Index(r *web.Request) *web.Response {
	loans, err := model.Query[models.Loan]().With("user", "product").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Loans/Index", inertia.Props{"loans": loans})
}

func Create(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().Where("stock", ">", 0).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Loans/Form", inertia.Props{"products": products})
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[StoreLoan]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	loan := models.Loan{UserID: user.ID, ProductID: input.ProductID, Quantity: input.Quantity, Status: models.LoanPending}
	if err := model.Create(r, &loan); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("loans.index")
}
