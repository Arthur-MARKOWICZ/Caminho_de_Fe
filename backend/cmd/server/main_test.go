package main

import "testing"

func TestStoreConfigPrefersFlagOverEnvironment(t *testing.T) {
	cases := []struct {
		name, flag, env, want string
	}{
		{"only environment", "", "postgres://env/a", "postgres://env/a"},
		{"flag overrides environment", "postgres://flag/b", "postgres://env/a", "postgres://flag/b"},
		{"only flag", "postgres://flag/b", "", "postgres://flag/b"},
		{"neither", "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := storeConfig(c.flag, c.env, 3)
			if got.URL != c.want || got.MaxConns != 3 {
				t.Errorf("storeConfig(%q, %q) = %+v; want URL %q, MaxConns 3", c.flag, c.env, got, c.want)
			}
		})
	}
}
