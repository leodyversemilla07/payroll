package bootstrap

import (
	neturl "net/url"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		Configure: configure,
	}
}

// configure adjusts the settings the environment provides.
func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.URL = postgresURL(cfg.Database.URL)
	cfg.Database.WriteURL = postgresURL(cfg.Database.WriteURL)

	for name, connection := range cfg.Database.Connections {
		connection.URL = postgresURL(connection.URL)
		connection.WriteURL = postgresURL(connection.WriteURL)
		cfg.Database.Connections[name] = connection
	}
}

// postgresURL reads the schema of a connection string the way the PostgreSQL
// driver expects it.
//
// The connection strings the repository shares carry the schema parameter for
// Prisma, which the server rejects as an unknown setting. The driver reads the
// search path from the search_path parameter instead.
func postgresURL(url string) string {
	if url == "" {
		return url
	}

	parsed, err := neturl.Parse(url)
	if err != nil {
		return url
	}

	query := parsed.Query()
	schema := query.Get("schema")
	if schema == "" {
		return url
	}

	query.Del("schema")
	if schema != "public" {
		query.Set("search_path", schema)
	}
	parsed.RawQuery = query.Encode()

	return parsed.String()
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": models.CurrentUser(r),
	}

	if user := models.CurrentUser(r); user != nil {
		props["auth.abilities"] = user.Abilities()
	}

	return props, nil
}
