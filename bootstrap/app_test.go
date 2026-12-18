package bootstrap

import "testing"

func TestPostgresURLDropsTheSchemaParameter(t *testing.T) {
	cases := map[string]string{
		"postgresql://postgres:password@localhost:5432/payroll_test?schema=public":  "postgresql://postgres:password@localhost:5432/payroll_test",
		"postgresql://postgres:password@localhost:5432/payroll_test":                "postgresql://postgres:password@localhost:5432/payroll_test",
		"postgresql://postgres:password@localhost:5432/payroll_test?schema=payroll": "postgresql://postgres:password@localhost:5432/payroll_test?search_path=payroll",
		"": "",
	}

	for url, want := range cases {
		if got := postgresURL(url); got != want {
			t.Errorf("postgresURL(%q) = %q, want %q", url, got, want)
		}
	}
}
