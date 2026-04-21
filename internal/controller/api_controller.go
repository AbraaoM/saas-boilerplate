package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"saas-boilerplate/internal/middleware"
	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
	"saas-boilerplate/internal/service"
)

// ApiAuthController handles auth endpoints for backend-only consumption.
type ApiAuthController struct {
	Auth *service.AuthService
}

func (c *ApiAuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid payload"})
		return
	}

	user, err := c.Auth.Authenticate(r.Context(), req.Email, req.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
		return
	}

	sessionID, err := c.Auth.CreateSession(r.Context(), user.ID, 24*time.Hour)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not create session"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int((24 * time.Hour).Seconds()),
	})

	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(*user)})
}

func (c *ApiAuthController) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_ = c.Auth.Logout(r.Context(), cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (c *ApiAuthController) Me(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not authenticated"})
		return
	}
	user, err := c.Auth.LoadCurrentUserBySession(r.Context(), cookie.Value)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not authenticated"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(*user)})
}

// ApiUserController handles JSON user endpoints.
type ApiUserController struct {
	Service *service.UserService
	Users   repository.UserRepository
}

func (c *ApiUserController) List(w http.ResponseWriter, r *http.Request) {
	users, err := c.Service.ListWithRoles(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not list users"})
		return
	}
	out := make([]apiUser, 0, len(users))
	for _, u := range users {
		out = append(out, toAPIUser(u))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (c *ApiUserController) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string  `json:"email"`
		Name     string  `json:"name"`
		Password string  `json:"password"`
		RoleIDs  []int64 `json:"role_ids"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid payload"})
		return
	}

	u, err := c.Service.Create(r.Context(), service.CreateUserInput{
		Email: req.Email, Name: req.Name, Password: req.Password, RoleIDs: req.RoleIDs,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": toAPIUser(*u)})
}

func (c *ApiUserController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid id"})
		return
	}

	var req struct {
		Email    string  `json:"email"`
		Name     string  `json:"name"`
		Password string  `json:"password"`
		RoleIDs  []int64 `json:"role_ids"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid payload"})
		return
	}

	u, err := c.Service.Update(r.Context(), service.UpdateUserInput{
		ID: id, Email: req.Email, Name: req.Name, Password: req.Password, RoleIDs: req.RoleIDs,
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "user not found"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(*u)})
}

func (c *ApiUserController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid id"})
		return
	}
	me := middleware.GetUser(r.Context())
	if me == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not authenticated"})
		return
	}
	if err := c.Service.Delete(r.Context(), id, me.ID); err != nil {
		if errors.Is(err, service.ErrSelfDelete) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "cannot delete own account"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not delete user"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ApiRoleController handles JSON role and permission matrix endpoints.
type ApiRoleController struct {
	Service *service.RoleService
}

func (c *ApiRoleController) List(w http.ResponseWriter, r *http.Request) {
	roles, err := c.Service.List(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not list roles"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": roles})
}

func (c *ApiRoleController) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid payload"})
		return
	}
	role := &model.Role{Name: req.Name, Description: req.Description}
	if err := c.Service.Create(r.Context(), role); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"role": role})
}

func (c *ApiRoleController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid id"})
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid payload"})
		return
	}
	role := &model.Role{ID: id, Name: req.Name, Description: req.Description}
	if err := c.Service.Update(r.Context(), role); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"role": role})
}

func (c *ApiRoleController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid id"})
		return
	}
	if err := c.Service.Delete(r.Context(), id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not delete role"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (c *ApiRoleController) Matrix(w http.ResponseWriter, r *http.Request) {
	rows, err := c.Service.Matrix(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not load matrix"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (c *ApiRoleController) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RoleID    int64 `json:"role_id"`
		ModuleID  int64 `json:"module_id"`
		CanRead   bool  `json:"can_read"`
		CanWrite  bool  `json:"can_write"`
		CanDelete bool  `json:"can_delete"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid payload"})
		return
	}
	if err := c.Service.UpsertPermission(r.Context(), model.Permission{
		RoleID: req.RoleID, ModuleID: req.ModuleID,
		CanRead: req.CanRead, CanWrite: req.CanWrite, CanDelete: req.CanDelete,
	}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not save permission"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type apiRole struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type apiUser struct {
	ID          int64     `json:"id"`
	Email       string    `json:"email"`
	Name        string    `json:"name"`
	Roles       []apiRole `json:"roles"`
	Permissions []string  `json:"permissions"`
}

func toAPIUser(u model.User) apiUser {
	roles := make([]apiRole, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, apiRole{ID: r.ID, Name: r.Name})
	}
	perms := make([]string, 0, len(u.Permissions))
	for _, p := range u.Permissions {
		if p.CanRead {
			perms = append(perms, p.ModuleSlug+":read")
		}
		if p.CanWrite {
			perms = append(perms, p.ModuleSlug+":write")
		}
		if p.CanDelete {
			perms = append(perms, p.ModuleSlug+":delete")
		}
	}
	return apiUser{ID: u.ID, Email: u.Email, Name: u.Name, Roles: roles, Permissions: perms}
}

func readJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
