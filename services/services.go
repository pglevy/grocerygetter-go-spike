package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// RegistrationCode is the invite code new users must enter. Sign-ups stay closed while it's empty.
	RegistrationCode string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		RegistrationCode: env.String("REGISTRATION_CODE"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
