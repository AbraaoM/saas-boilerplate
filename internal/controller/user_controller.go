package controller

import (
	"net/http"
	"strconv"

	"golang.org/x/crypto/bcrypt"

	"saas-boilerplate/internal/middleware"
	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
	v "saas-boilerplate/internal/view"
)

// UserController handles CRUD operations for users.
type UserController struct {
	Users repository.UserRepository
	Roles repository.RoleRepository
}

// Index lists all users (GET /users).
func (c *UserController) Index(w http.ResponseWriter, r *http.Request) {
	users, err := c.Users.List(r.Context())
	if err != nil {
		http.Error(w, "erro ao carregar usuários", http.StatusInternalServerError)
		return
	}
	// Load roles for each user so we can display them in the table.
	for i := range users {
		_ = c.Users.LoadRoles(r.Context(), &users[i])
	}
	v.Render(w, r, "users/index", v.Data{
		CurrentUser: middleware.GetUser(r.Context()),
		Flash:       v.PopFlash(w, r),
		Page:        users,
	})
}

// New renders the create user form (GET /users/new).
func (c *UserController) New(w http.ResponseWriter, r *http.Request) {
	roles, _ := c.Roles.List(r.Context())
	v.Render(w, r, "users/form", v.Data{
		CurrentUser: middleware.GetUser(r.Context()),
		Page:        formData{Roles: roles},
	})
}

// Create handles the form submission to create a user (POST /users).
func (c *UserController) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(r.FormValue("password")), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	user := &model.User{
		Email:        r.FormValue("email"),
		Name:         r.FormValue("name"),
		PasswordHash: string(hash),
	}
	if err := c.Users.Create(r.Context(), user); err != nil {
		roles, _ := c.Roles.List(r.Context())
		v.Render(w, r, "users/form", v.Data{
			CurrentUser: middleware.GetUser(r.Context()),
			FormError:   "Erro ao criar usuário: " + err.Error(),
			Page:        formData{User: user, Roles: roles},
		})
		return
	}

	roleIDs := parseIDs(r.Form["role_ids[]"])
	_ = c.Users.SetRoles(r.Context(), user.ID, roleIDs)

	v.SetFlash(w, "Usuário criado com sucesso.")
	http.Redirect(w, r, "/users", http.StatusSeeOther)
}

// Edit renders the edit form for an existing user (GET /users/{id}/edit).
func (c *UserController) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user, err := c.Users.FindByID(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_ = c.Users.LoadRoles(r.Context(), user)
	roles, _ := c.Roles.List(r.Context())

	v.Render(w, r, "users/form", v.Data{
		CurrentUser: middleware.GetUser(r.Context()),
		Page:        formData{User: user, Roles: roles},
	})
}

// Update handles the edit form submission (POST /users/{id}).
func (c *UserController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	user, err := c.Users.FindByID(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	user.Email = r.FormValue("email")
	user.Name = r.FormValue("name")

	// Only update password if a new one was provided.
	if pw := r.FormValue("password"); pw != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "erro interno", http.StatusInternalServerError)
			return
		}
		user.PasswordHash = string(hash)
	}

	if err := c.Users.Update(r.Context(), user); err != nil {
		roles, _ := c.Roles.List(r.Context())
		v.Render(w, r, "users/form", v.Data{
			CurrentUser: middleware.GetUser(r.Context()),
			FormError:   "Erro ao atualizar: " + err.Error(),
			Page:        formData{User: user, Roles: roles},
		})
		return
	}

	roleIDs := parseIDs(r.Form["role_ids[]"])
	_ = c.Users.SetRoles(r.Context(), user.ID, roleIDs)

	v.SetFlash(w, "Usuário atualizado com sucesso.")
	http.Redirect(w, r, "/users", http.StatusSeeOther)
}

// Delete removes a user (DELETE /users/{id}).
// HTMX sends a DELETE request; we respond with a 200 so HTMX removes the row.
func (c *UserController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	// Prevent self-deletion.
	me := middleware.GetUser(r.Context())
	if me != nil && me.ID == id {
		http.Error(w, "Você não pode excluir sua própria conta.", http.StatusForbidden)
		return
	}
	if err := c.Users.Delete(r.Context(), id); err != nil {
		http.Error(w, "Erro ao excluir usuário.", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK) // 200 tells HTMX the swap succeeded
}

// ---------- helpers --------------------------------------------------------

// formData bundles what the user form template needs.
type formData struct {
	User  *model.User
	Roles []model.Role
}

// parseIDs converts a slice of string IDs to int64.
func parseIDs(strs []string) []int64 {
	ids := make([]int64, 0, len(strs))
	for _, s := range strs {
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}
