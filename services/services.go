package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// Notifications sends the messages the portal shows to its users.
	Notifications *Notifier
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Notifications: NewNotifier()}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
