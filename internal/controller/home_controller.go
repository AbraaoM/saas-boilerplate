package controller

import "net/http"

// HomeController handles requests for the home page.
type HomeController struct{}

func (c *HomeController) Index(w http.ResponseWriter, r *http.Request) {
	// TODO: render view
}
