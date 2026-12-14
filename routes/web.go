package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/loanapprovals"
	"app/handlers/loanreturns"
	"app/handlers/loans"
	"app/handlers/products"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store).Name("login.store")
	route.Post("/logout", sessions.Destroy).Name("logout")
	route.Resource("products", routing.Resource{
		Index: products.Index, Create: products.Create, Store: products.Store,
		Show: products.Show, Edit: products.Edit, Update: products.Update, Destroy: products.Destroy,
	})
	route.Get("/loans", loans.Index).Name("loans.index")
	route.Get("/loans/create", loans.Create).Name("loans.create")
	route.Post("/loans", loans.Store).Name("loans.store")
	route.Post("/loans/{loan}/approve", loanapprovals.Store).Name("loans.approve")
	route.Post("/loans/{loan}/return", loanreturns.Store).Name("loans.return")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
