package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersSeeTheirOwnNotifications(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	notification := client.Create(factories.Notification.Recycle(organization, user))

	client.ActingAs(&user).Get("/notifications").
		AssertOK().
		AssertInertia("Notifications/Index").
		AssertProp("notifications.0.id", notification.ID).
		AssertProp("unreadCount", 1)
}

func TestTheNotificationListHidesTheNotificationsOfOtherUsers(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	other := client.Create(factories.User.Recycle(organization))
	client.Create(factories.Notification.Recycle(organization, other))

	client.ActingAs(&user).Get("/notifications").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("notifications", 0)
		})
}

func TestTheNotificationListHidesTheNotificationsOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	client.Create(factories.Notification.Recycle(other, user))

	client.ActingAs(&user).Get("/notifications").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("notifications", 0)
		})
}

func TestTheNotificationListCanShowOnlyTheUnreadNotifications(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.Create(factories.Notification.Recycle(organization, user))

	client.Create(factories.Notification.State(factories.Read).Recycle(organization, user))

	client.ActingAs(&user).Get("/notifications?unreadOnly=true").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("notifications", 1)
		})
}

func TestUsersCanMarkANotificationAsRead(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	notification := client.Create(factories.Notification.Recycle(organization, user))

	client.ActingAs(&user).Post("/notifications/"+notification.ID+"/read", url.Values{}).
		AssertRedirect("/notifications")

	fresh, err := model.Query[models.Notification]().Where("id", "=", notification.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !fresh.IsRead {
		t.Fatal("the notification is still unread")
	}

	if fresh.ReadAt == nil {
		t.Fatal("the notification has no read time")
	}
}

func TestUsersCannotMarkTheNotificationOfAnotherUserAsRead(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	other := client.Create(factories.User.Recycle(organization))
	notification := client.Create(factories.Notification.Recycle(organization, other))

	client.ActingAs(&user).Post("/notifications/"+notification.ID+"/read", url.Values{}).AssertNotFound()

	fresh, err := model.Query[models.Notification]().Where("id", "=", notification.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if fresh.IsRead {
		t.Fatal("the notification was marked as read")
	}
}

func TestUsersCanMarkEveryNotificationAsRead(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	other := client.Create(factories.User.Recycle(organization))

	for range 2 {
		client.Create(factories.Notification.Recycle(organization, user))
	}

	stranger := client.Create(factories.Notification.Recycle(organization, other))

	client.ActingAs(&user).Post("/notifications/read-all", url.Values{}).AssertRedirect("/notifications")

	unread, err := model.Query[models.Notification]().
		Where("userId", "=", user.ID).
		Where("isRead", "=", false).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if unread != 0 {
		t.Fatalf("%d notifications are still unread", unread)
	}

	fresh, err := model.Query[models.Notification]().Where("id", "=", stranger.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if fresh.IsRead {
		t.Fatal("the notification of another user was marked as read")
	}
}
