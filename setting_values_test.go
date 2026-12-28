package main

import (
	"strings"
	"testing"
)

// A mistake in a compose file can put a password into any setting, so no line of
// a start may show what a setting holds, only its name. Each case is a whole
// start of the real program with a value it cannot use, which ends it.
func TestAStartShowsNoSettingsValue(t *testing.T) {
	const value = "pa55-in-the-wrong-place"
	for name, settings := range map[string][]string{
		"settings that end the start together": {"SCROLLBACK", "MAX_SESSIONS", "IDLE_TIMEOUT", "PERSIST_SCROLLBACK", "LOG_LEVEL", "ALLOWED_HOSTS"},
		"the folder":                           {"WORK_DIR"},
		"the file with the password":           {"AUTH_PASSWORD_FILE"},
		"the address and the proxies":          {"LISTEN_ADDR", "TRUSTED_PROXIES"},
	} {
		t.Run(name, func(t *testing.T) {
			env := map[string]string{}
			for _, key := range settings {
				env[key] = "/" + value + ":" + value // no path, number, address or host
			}
			setServerEnv(t, env)
			stderr, _, code := runMainChild(t, childRun{})
			if code == 0 {
				t.Errorf("exit status = 0, want a refused start")
			}
			if strings.Contains(stderr, value) {
				t.Errorf("the log shows the value: %s", stderr)
			}
			for _, key := range settings {
				if !strings.Contains(stderr, key) {
					t.Errorf("the log does not name %s: %s", key, stderr)
				}
			}
		})
	}
}
