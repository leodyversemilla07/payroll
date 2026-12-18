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

	// The queues keep a Redis database of their own, so clearing the cache
	// never erases the jobs that wait for a worker.
	cfg.Redis.Connections["queues"] = config.RedisConnection{
		URL: env.String("REDIS_QUEUES_URL", env.String("REDIS_URL", "redis://127.0.0.1:6379")),
		DB:  env.Int("REDIS_QUEUES_DB", 2),
	}

	// The documents of the employer — the payslips and the exports of the
	// regulators — live in the object storage of the deployment, and the
	// local disk holds them when the deployment has no object storage.
	if env.String("AWS_BUCKET", "") == "" {
		cfg.Filesystems.Disks["documents"] = config.LocalDisk{
			Root: env.String("FILESYSTEM_DOCUMENTS_PATH", "storage/app/documents"),
		}
	} else {
		cfg.Filesystems.Disks["documents"] = config.S3Disk{
			Bucket:    env.String("AWS_BUCKET", ""),
			Region:    env.String("AWS_DEFAULT_REGION", "us-east-1"),
			Endpoint:  env.String("AWS_ENDPOINT", ""),
			PathStyle: env.Bool("AWS_USE_PATH_STYLE_ENDPOINT", false),
			URL:       env.String("AWS_URL", ""),
			Credentials: config.AWSCredentials{
				AccessKeyID:     env.String("AWS_ACCESS_KEY_ID", ""),
				SecretAccessKey: env.String("AWS_SECRET_ACCESS_KEY", ""),
			},
		}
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
