package notifications

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Filters are the query parameters of the notification list.
type Filters struct {
	UnreadOnly bool `json:"unreadOnly"`
	Limit      int  `json:"limit"`
}

// Rules validates the query parameters of the notification list.
func (f Filters) Rules() validation.Rules {
	return validation.For(&f,
		rule.Field(&f.UnreadOnly, rule.Boolean),
		rule.Field(&f.Limit, rule.Min(1), rule.Max(100)),
	)
}

// Index lists the notifications of the signed-in user.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	filters := Filters{Limit: 20}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	notifications, unread, err := list(r, user, filters)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"notifications": notifications,
		"unreadCount":   unread,
		"unreadOnly":    filters.UnreadOnly,
	})
}

// MarkRead marks one notification of the signed-in user as read.
func MarkRead(r *web.Request) *web.Response {
	notification, err := model.FromRoute[models.Notification](r, "notification")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateNotification(&notification)); err != nil {
		return web.Fail(err)
	}

	if !notification.IsRead {
		values := db.Values{"isRead": true, "readAt": date.Now(r.Context())}
		if err := model.Update(r.Context(), &notification, values); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/notifications")
}

// MarkAllRead marks every notification of the signed-in user as read.
func MarkAllRead(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	values := db.Values{"isRead": true, "readAt": date.Now(r.Context())}
	if _, err := model.Query[models.Notification]().
		Where("organizationId", "=", user.OrganizationID).
		Where("userId", "=", user.ID).
		Where("isRead", "=", false).
		Update(r.Context(), values); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notifications")
}

// list reads the notifications of the user and the number of unread ones.
func list(r *web.Request, user *models.User, filters Filters) ([]models.Notification, int, error) {
	query := model.Query[models.Notification]().
		Where("organizationId", "=", user.OrganizationID).
		Where("userId", "=", user.ID).
		OrderByDesc("createdAt")

	if filters.UnreadOnly {
		query = query.Where("isRead", "=", false)
	}

	notifications, err := query.Limit(filters.Limit).Get(r.Context())
	if err != nil {
		return nil, 0, err
	}

	unread, err := model.Query[models.Notification]().
		Where("organizationId", "=", user.OrganizationID).
		Where("userId", "=", user.ID).
		Where("isRead", "=", false).
		Count(r.Context())
	if err != nil {
		return nil, 0, err
	}

	return notifications, unread, nil
}
