package config

import "testing"

func TestLoadDefaultAddr(t *testing.T) {
	t.Setenv("SPEEDTEST_ADDR", "")

	if got := Load().Addr; got != ":8090" {
		t.Fatalf("Load().Addr = %q, want :8090", got)
	}
}

func TestDatabaseURLFromParts(t *testing.T) {
	t.Setenv("SPEEDTEST_DATABASE_URL", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SPEEDTEST_DB_HOST", "192.168.6.111")
	t.Setenv("SPEEDTEST_DB_PORT", "5432")
	t.Setenv("SPEEDTEST_DB_USER", "speedtest")
	t.Setenv("SPEEDTEST_DB_PASSWORD", "texas")
	t.Setenv("SPEEDTEST_DB_NAME", "speed")
	t.Setenv("SPEEDTEST_DB_SSLMODE", "disable")

	got := databaseURLFromEnv()
	want := "postgres://speedtest:texas@192.168.6.111:5432/speed?sslmode=disable"
	if got != want {
		t.Fatalf("databaseURLFromEnv() = %q, want %q", got, want)
	}
}

func TestDatabaseURLPrefersExplicitURL(t *testing.T) {
	t.Setenv("SPEEDTEST_DATABASE_URL", "postgres://explicit/db")
	t.Setenv("DATABASE_URL", "postgres://fallback/db")
	t.Setenv("SPEEDTEST_DB_HOST", "192.168.6.111")

	if got := databaseURLFromEnv(); got != "postgres://explicit/db" {
		t.Fatalf("databaseURLFromEnv() = %q", got)
	}
}
