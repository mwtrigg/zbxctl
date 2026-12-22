package config

import (
	"errors"
	"testing"
)

// An address from the environment must not receive credentials the file holds for another one.
func TestCredentialsStayOnTheirAddress(t *testing.T) {
	const head = "current_context: a\ncontexts:\n  a:\n"
	for _, tc := range []struct {
		name, file string
		env        map[string]string
		refused    bool
	}{
		{"stored token", "    url: https://real.example\n    api_token: t\n", map[string]string{"ZBXCTL_URL": "https://other.example"}, true},
		{"own token too", "    url: https://real.example\n    api_token: t\n", map[string]string{"ZBXCTL_URL": "https://other.example", "ZBXCTL_API_TOKEN": "x"}, false},
		{"own token, same url", "    url: https://real.example\n    api_token: t\n", map[string]string{"ZBXCTL_API_TOKEN": "x"}, false},
		{"same url written differently", "    url: https://real.example\n    api_token: t\n", map[string]string{"ZBXCTL_URL": "HTTPS://Real.Example:443/"}, false},
		{"stored secret", "    url: https://real.example\n    password: s\n", map[string]string{"ZBXCTL_URL": "https://other.example"}, true},
		{"own secret too", "    url: https://real.example\n    password: s\n", map[string]string{"ZBXCTL_URL": "https://other.example", "ZBXCTL_PASSWORD": "x"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeConfig(t, head+tc.file)
			for _, k := range []string{"ZBXCTL_API_TOKEN", "ZBXCTL_CONTEXT", "ZBXCTL_PASSWORD", "ZBXCTL_URL"} {
				t.Setenv(k, tc.env[k])
			}
			_, _, err := LoadConfig("")
			if tc.refused != errors.Is(err, ErrNotConfigured) || (!tc.refused && err != nil) {
				t.Fatalf("refused=%v, got %v", tc.refused, err)
			}
		})
	}
}
