// Package router wires all routes to their handlers.
package router

import (
	"net/http"

	"saas-boilerplate/internal/controller"
	"saas-boilerplate/internal/middleware"
	"saas-boilerplate/internal/repository"
	v "saas-boilerplate/internal/view"
)

// Deps groups all dependencies needed to build the router.
type Deps struct {
	Users       repository.UserRepository
	Roles       repository.RoleRepository
	Modules     repository.ModuleRepository
	Permissions repository.PermissionRepository
	Sessions    repository.SessionRepository
}

// New returns a configured http.ServeMux with all application routes.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	// ---- Static files ----
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// ---- Auth (public, no login required) ----
	auth := &controller.AuthController{Users: d.Users, Sessions: d.Sessions}
	mux.HandleFunc("GET /login", auth.ShowLogin)
	mux.HandleFunc("POST /login", auth.Login)
	mux.HandleFunc("POST /logout", auth.Logout)

	// ---- Root redirect ----
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	})

	// ---- Middleware stack for protected routes ----
	authMW := &middleware.Auth{Sessions: d.Sessions, Users: d.Users}
	require := authMW.RequireAuth // shorthand

	// ---- Dashboard ----
	mux.Handle("GET /dashboard", require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v.Render(w, r, "dashboard", v.Data{
			CurrentUser: middleware.GetUser(r.Context()),
			Flash:       v.PopFlash(w, r),
		})
	})))

	// ---- Users (require "users" module permission) ----
	users := &controller.UserController{Users: d.Users, Roles: d.Roles}
	mux.Handle("GET /users",
		require(middleware.RequirePermission("users", "read")(http.HandlerFunc(users.Index))))
	mux.Handle("GET /users/new",
		require(middleware.RequirePermission("users", "write")(http.HandlerFunc(users.New))))
	mux.Handle("POST /users",
		require(middleware.RequirePermission("users", "write")(http.HandlerFunc(users.Create))))
	mux.Handle("GET /users/{id}/edit",
		require(middleware.RequirePermission("users", "write")(http.HandlerFunc(users.Edit))))
	mux.Handle("POST /users/{id}",
		require(middleware.RequirePermission("users", "write")(http.HandlerFunc(users.Update))))
	mux.Handle("DELETE /users/{id}",
		require(middleware.RequirePermission("users", "delete")(http.HandlerFunc(users.Delete))))

	// ---- Roles ----
	roles := &controller.RoleController{
		Roles: d.Roles, Modules: d.Modules, Permissions: d.Permissions,
	}
	mux.Handle("GET /roles",
		require(middleware.RequirePermission("roles", "read")(http.HandlerFunc(roles.Index))))
	mux.Handle("GET /roles/matrix",
		require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.Matrix))))
	mux.Handle("PUT /roles/permissions",
		require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.UpdatePermission))))
	mux.Handle("GET /roles/new",
		require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.New))))
	mux.Handle("POST /roles",
		require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.Create))))
	mux.Handle("GET /roles/{id}/edit",
		require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.Edit))))
	mux.Handle("POST /roles/{id}",
		require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.Update))))
	mux.Handle("DELETE /roles/{id}",
		require(middleware.RequirePermission("roles", "delete")(http.HandlerFunc(roles.Delete))))

	return mux
}
