package config

import "testing"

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
