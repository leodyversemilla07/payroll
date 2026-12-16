package feature_test

import (
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/tests"
)

// The queues keep a Redis database of their own, so clearing the cache never
// erases the jobs that wait for a worker.
func TestTheQueuesKeepARedisDatabaseOfTheirOwn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"REDIS_URL":              "redis://127.0.0.1:6379",
		"REDIS_CACHE_DB":         "1",
		"REDIS_QUEUES_URL":       "redis://127.0.0.1:6379",
		"REDIS_QUEUES_DB":        "2",
		"QUEUE_CONNECTION":       "redis",
		"REDIS_QUEUE_CONNECTION": "queues",
	}))

	cfg := config.From(client.Context())

	queues, ok := cfg.Redis.Connections["queues"]
	if !ok {
		t.Fatal("the application has no Redis connection for its queues")
	}

	if queues.DB != 2 {
		t.Fatalf("the queues use the Redis database %d, expected 2", queues.DB)
	}

	if cfg.Cache.RedisConnection != "cache" {
		t.Fatalf("the cache uses the Redis connection %q, expected the cache connection", cfg.Cache.RedisConnection)
	}

	cache, ok := cfg.Redis.Connections["cache"]
	if !ok {
		t.Fatal("the application has no Redis connection for its cache")
	}

	if cache.DB != 1 {
		t.Fatalf("the cache uses the Redis database %d, expected 1", cache.DB)
	}
}

// The documents of the employer live in the object storage of the deployment,
// and in the local disk when the deployment has no object storage.
func TestTheDocumentsLiveInTheObjectStorageOfTheDeployment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"AWS_BUCKET":                  "payroll-payslips",
		"AWS_ENDPOINT":                "http://127.0.0.1:9000",
		"AWS_USE_PATH_STYLE_ENDPOINT": "true",
		"AWS_ACCESS_KEY_ID":           "minioadmin",
		"AWS_SECRET_ACCESS_KEY":       "minioadminpassword",
	}))

	cfg := config.From(client.Context())

	documents, ok := cfg.Filesystems.Disks["documents"]
	if !ok {
		t.Fatal("the application has no disk for its documents")
	}

	disk, ok := documents.(config.S3Disk)
	if !ok {
		t.Fatalf("the documents live on a %T, expected the object storage", documents)
	}

	if disk.Bucket != "payroll-payslips" {
		t.Fatalf("the documents live in the bucket %q, expected the bucket of the employer", disk.Bucket)
	}

	if disk.Endpoint != "http://127.0.0.1:9000" {
		t.Fatalf("the documents live at %q, expected the endpoint of the deployment", disk.Endpoint)
	}

	if !disk.PathStyle {
		t.Fatal("the documents live at an endpoint that needs the path-style URLs")
	}
}

// Without object storage, the documents live in the local disk of the server.
func TestTheDocumentsFallBackToTheLocalDisk(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"AWS_BUCKET": "",
	}))

	cfg := config.From(client.Context())

	documents, ok := cfg.Filesystems.Disks["documents"]
	if !ok {
		t.Fatal("the application has no disk for its documents")
	}

	if _, ok := documents.(config.LocalDisk); !ok {
		t.Fatalf("the documents live on a %T, expected the local disk", documents)
	}
}
