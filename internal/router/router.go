// Package router wires all routes to their handlers.
package router

import (
	"net/http"

	"saas-boilerplate/internal/controller"
	"saas-boilerplate/internal/middleware"
	"saas-boilerplate/internal/repository"
	"saas-boilerplate/internal/service"
	v "saas-boilerplate/internal/view"
)

// Deps groups all dependencies needed to build the router.
type Deps struct {
	Users       repository.UserRepository
	Roles       repository.RoleRepository
	Modules     repository.ModuleRepository
	Permissions repository.PermissionRepository
	Sessions    repository.SessionRepository
	EnableWeb   bool
	EnableAPI   bool
}

// New returns a configured http.ServeMux with web and/or API routes.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	// Shared services used by both web and API transports.
	authService := &service.AuthService{Users: d.Users, Sessions: d.Sessions}
	userService := &service.UserService{Users: d.Users}
	roleService := &service.RoleService{Roles: d.Roles, Permissions: d.Permissions}

	authMW := &middleware.Auth{Sessions: d.Sessions, Users: d.Users}
	requireWeb := authMW.RequireAuth
	requireAPI := authMW.RequireAuthAPI

	if d.EnableWeb {
		registerWebRoutes(mux, d, authService, userService, roleService, requireWeb)
	}
	registerAPIRoutes(mux, d, authService, userService, roleService, requireAPI)

	if !d.EnableWeb {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		})
	}

	return mux
}

func registerWebRoutes(
	mux *http.ServeMux,
	d Deps,
	authService *service.AuthService,
	userService *service.UserService,
	roleService *service.RoleService,
	require func(http.Handler) http.Handler,
) {
	// ---- Static files ----
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// ---- Auth (public, no login required) ----
	auth := &controller.AuthController{Auth: authService}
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

	// ---- Dashboard ----
	mux.Handle("GET /dashboard", require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v.Render(w, r, "dashboard", v.Data{
			CurrentUser: middleware.GetUser(r.Context()),
			Flash:       v.PopFlash(w, r),
		})
	})))

	// ---- Users ----
	users := &controller.UserController{Users: d.Users, Roles: d.Roles, Service: userService}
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
	roles := &controller.RoleController{Service: roleService}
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
}

func registerAPIRoutes(
	mux *http.ServeMux,
	d Deps,
	authService *service.AuthService,
	userService *service.UserService,
	roleService *service.RoleService,
	require func(http.Handler) http.Handler,
) {
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	auth := &controller.ApiAuthController{Auth: authService}
	users := &controller.ApiUserController{Service: userService, Users: d.Users}
	roles := &controller.ApiRoleController{Service: roleService}

	mux.HandleFunc("POST /api/login", auth.Login)
	mux.HandleFunc("POST /api/logout", auth.Logout)
	mux.Handle("GET /api/me", require(http.HandlerFunc(auth.Me)))

	mux.Handle("GET /api/users", require(middleware.RequirePermission("users", "read")(http.HandlerFunc(users.List))))
	mux.Handle("POST /api/users", require(middleware.RequirePermission("users", "write")(http.HandlerFunc(users.Create))))
	mux.Handle("PUT /api/users/{id}", require(middleware.RequirePermission("users", "write")(http.HandlerFunc(users.Update))))
	mux.Handle("DELETE /api/users/{id}", require(middleware.RequirePermission("users", "delete")(http.HandlerFunc(users.Delete))))

	mux.Handle("GET /api/roles", require(middleware.RequirePermission("roles", "read")(http.HandlerFunc(roles.List))))
	mux.Handle("POST /api/roles", require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.Create))))
	mux.Handle("PUT /api/roles/{id}", require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.Update))))
	mux.Handle("DELETE /api/roles/{id}", require(middleware.RequirePermission("roles", "delete")(http.HandlerFunc(roles.Delete))))
	mux.Handle("GET /api/roles/matrix", require(middleware.RequirePermission("roles", "read")(http.HandlerFunc(roles.Matrix))))
	mux.Handle("PUT /api/roles/permissions", require(middleware.RequirePermission("roles", "write")(http.HandlerFunc(roles.UpdatePermission))))
}
