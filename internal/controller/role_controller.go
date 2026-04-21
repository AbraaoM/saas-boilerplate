package controller

import (
	"net/http"
	"strconv"

	"saas-boilerplate/internal/middleware"
	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
	v "saas-boilerplate/internal/view"
)

// RoleController handles CRUD for roles and the responsibility matrix.
type RoleController struct {
	Roles       repository.RoleRepository
	Modules     repository.ModuleRepository
	Permissions repository.PermissionRepository
}

// Index lists all roles (GET /roles).
func (c *RoleController) Index(w http.ResponseWriter, r *http.Request) {
	roles, err := c.Roles.List(r.Context())
	if err != nil {
		http.Error(w, "erro ao carregar roles", http.StatusInternalServerError)
		return
	}
	v.Render(w, r, "roles/index", v.Data{
		CurrentUser: middleware.GetUser(r.Context()),
		Flash:       v.PopFlash(w, r),
		Page:        roles,
	})
}

// New renders the create role form (GET /roles/new).
func (c *RoleController) New(w http.ResponseWriter, r *http.Request) {
	v.Render(w, r, "roles/form", v.Data{
		CurrentUser: middleware.GetUser(r.Context()),
	})
}

// Create stores a new role (POST /roles).
func (c *RoleController) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	role := &model.Role{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
	}
	if err := c.Roles.Create(r.Context(), role); err != nil {
		v.Render(w, r, "roles/form", v.Data{
			CurrentUser: middleware.GetUser(r.Context()),
			FormError:   "Erro ao criar role: " + err.Error(),
			Page:        role,
		})
		return
	}
	v.SetFlash(w, "Role criada com sucesso.")
	http.Redirect(w, r, "/roles", http.StatusSeeOther)
}

// Edit renders the edit form (GET /roles/{id}/edit).
func (c *RoleController) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	role, err := c.Roles.FindByID(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	v.Render(w, r, "roles/form", v.Data{
		CurrentUser: middleware.GetUser(r.Context()),
		Page:        role,
	})
}

// Update stores edits to a role (POST /roles/{id}).
func (c *RoleController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	role := &model.Role{
		ID:          id,
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
	}
	if err := c.Roles.Update(r.Context(), role); err != nil {
		v.Render(w, r, "roles/form", v.Data{
			CurrentUser: middleware.GetUser(r.Context()),
			FormError:   "Erro ao atualizar role: " + err.Error(),
			Page:        role,
		})
		return
	}
	v.SetFlash(w, "Role atualizada.")
	http.Redirect(w, r, "/roles", http.StatusSeeOther)
}

// Delete removes a role (DELETE /roles/{id}).
func (c *RoleController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := c.Roles.Delete(r.Context(), id); err != nil {
		http.Error(w, "Erro ao excluir role.", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Matrix renders the responsibility matrix (GET /roles/matrix).
func (c *RoleController) Matrix(w http.ResponseWriter, r *http.Request) {
	rows, err := c.Permissions.Matrix(r.Context())
	if err != nil {
		http.Error(w, "erro ao carregar matriz", http.StatusInternalServerError)
		return
	}
	v.Render(w, r, "roles/matrix", v.Data{
		CurrentUser: middleware.GetUser(r.Context()),
		Flash:       v.PopFlash(w, r),
		Page:        rows,
	})
}

// UpdatePermission upserts one cell in the responsibility matrix (PUT /roles/permissions).
// Called by HTMX when a checkbox changes.
func (c *RoleController) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	roleID, _ := strconv.ParseInt(r.FormValue("role_id"), 10, 64)
	moduleID, _ := strconv.ParseInt(r.FormValue("module_id"), 10, 64)

	perm := model.Permission{
		RoleID:    roleID,
		ModuleID:  moduleID,
		CanRead:   r.FormValue("can_read") == "true",
		CanWrite:  r.FormValue("can_write") == "true",
		CanDelete: r.FormValue("can_delete") == "true",
	}

	if err := c.Permissions.Upsert(r.Context(), perm); err != nil {
		http.Error(w, "Erro ao salvar permissão.", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK) // HTMX expects 200 for successful partial updates
}
