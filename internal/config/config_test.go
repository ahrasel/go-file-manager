package config

import (
	"os"
	"testing"
)

func TestParseSizeToBytes_Valid(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{in: "100", want: 100},
		{in: "100B", want: 100},
		{in: "100K", want: 100 * 1024},
		{in: "100KB", want: 100 * 1024},
		{in: "100M", want: 100 * 1024 * 1024},
		{in: "100MB", want: 100 * 1024 * 1024},
		{in: "2GiB", want: 2 * 1024 * 1024 * 1024},
	}

	for _, tc := range cases {
		got, err := parseSizeToBytes(tc.in)
		if err != nil {
			t.Fatalf("input %q expected success, got err: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("input %q expected %d, got %d", tc.in, tc.want, got)
		}
	}
}

func TestParseSizeToBytes_Invalid(t *testing.T) {
	cases := []string{"", "abc", "-10MB", "0MB"}
	for _, in := range cases {
		if _, err := parseSizeToBytes(in); err == nil {
			t.Fatalf("input %q expected error", in)
		}
	}
}

func TestLoad_AuthEnabledRequiresCredentials(t *testing.T) {
	t.Setenv("ROOT_PATH", t.TempDir())
	t.Setenv("AUTH_ENABLED", "true")
	t.Setenv("AUTH_USERNAME", "")
	t.Setenv("AUTH_PASSWORD", "")

	_, err := Load()
	if err == nil {
		t.Fatalf("expected auth credential validation error")
	}
}

func TestLoad_AuthEnabledWithCredentials(t *testing.T) {
	t.Setenv("ROOT_PATH", t.TempDir())
	t.Setenv("AUTH_ENABLED", "true")
	t.Setenv("AUTH_USERNAME", "admin")
	t.Setenv("AUTH_PASSWORD", "secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if !cfg.AuthEnabled {
		t.Fatalf("expected auth enabled")
	}
	if cfg.AuthUsername != "admin" || cfg.AuthPassword != "secret" {
		t.Fatalf("unexpected auth credentials in config")
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
