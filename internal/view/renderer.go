// Package view provides the template renderer shared by all controllers.
package view

import (
	"html/template"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"

	"saas-boilerplate/internal/model"
)

// Data is passed to every template render call.
type Data struct {
	CurrentUser *model.User
	Flash       string // one-time success/info message
	FormError   string // validation error shown near the form
	Page        any    // page-specific data (typed differently per controller)
}

// Render executes the layout + page template pair.
// When the request carries an HX-Request header (HTMX), only the inner
// "content" block is rendered — no full-page layout wrapping.
func Render(w http.ResponseWriter, r *http.Request, page string, data Data) {
	isHtmx := r.Header.Get("HX-Request") == "true"

	files := []string{
		filepath.Join("internal", "view", "layout.html"),
		filepath.Join("internal", "view", page+".html"),
	}

	// FuncMap exposes helpers available inside every template.
	funcMap := template.FuncMap{
		"dict": func(values ...any) (map[string]any, error) {
			if len(values)%2 != 0 {
				return nil, fmt.Errorf("dict expects even number of args")
			}
			m := make(map[string]any, len(values)/2)
			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict keys must be strings")
				}
				m[key] = values[i+1]
			}
			return m, nil
		},
		"hasRole": func(u *model.User, name string) bool {
			return u != nil && u.HasRole(name)
		},
		"can": func(u *model.User, slug, action string) bool {
			return u != nil && u.Can(slug, action)
		},
	}

	t, err := template.New("").Funcs(funcMap).ParseFiles(files...)
	if err != nil {
		http.Error(w, "template parse error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmplName := "layout"
	if isHtmx {
		tmplName = "content"
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, tmplName, data); err != nil {
		http.Error(w, "template render error: "+err.Error(), http.StatusInternalServerError)
	}
}

// SetFlash writes a one-time message cookie that is read on the next request.
func SetFlash(w http.ResponseWriter, msg string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "_flash",
		Value:    url.QueryEscape(msg),
		Path:     "/",
		MaxAge:   60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// PopFlash reads the flash cookie and immediately expires it.
func PopFlash(w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie("_flash")
	if err != nil {
		return ""
	}
	// Expire the cookie so it is only shown once.
	http.SetCookie(w, &http.Cookie{
		Name:     "_flash",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	msg, _ := url.QueryUnescape(c.Value)
	return msg
}
