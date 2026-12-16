package dashboard

import (
	"database/sql"
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show renders the portal dashboard.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	organization, err := model.Query[models.Organization]().
		Where("id", "=", user.OrganizationID).
		First(r.Context())
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"organization": organization,
		"abilities":    user.Abilities(),
	})
}
