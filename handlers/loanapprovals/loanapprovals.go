package loanapprovals

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	loan, err := model.FromRoute[models.Loan](r, "loan")
	if err != nil {
		return web.Fail(err)
	}
	if loan.Status != models.LoanPending {
		return web.Abort(422)
	}
	product, err := model.Find[models.Product](r, loan.ProductID)
	if err != nil {
		return web.Fail(err)
	}
	if product.Stock < loan.Quantity {
		return web.Abort(422)
	}
	product.Stock -= loan.Quantity
	loan.Status = models.LoanApproved
	now := date.Now(r)
	loan.ApprovedAt = &now
	if err := model.Save(r, &product); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &loan); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("loans.index")
}
