package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/cartitems"
	"app/handlers/favoriteexports"
	"app/handlers/items"
	"app/handlers/purchaseditems"
	"app/handlers/purchases"
	"app/handlers/registrations"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", items.Index).Name("home")
		route.Post("/items", items.Store)
		route.Patch("/items/{item}", items.Update)
		route.Delete("/items/{item}", items.Destroy)
		route.Post("/items/{item}/purchase", purchases.Store)
		route.Delete("/items/{item}/purchase", purchases.Destroy)
		route.Delete("/purchased-items", purchaseditems.Destroy)
		route.Post("/items/{item}/cart", cartitems.Store)
		route.Delete("/items/{item}/cart", cartitems.Destroy)
		route.Get("/favorites/export", favoriteexports.Show)
		route.Post("/logout", sessions.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
