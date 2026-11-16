package main

import "testing"

func TestUnknownAndWrongMethodRoutesReturnJSONErrors(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		method, path string
		status       int
		code         string
	}{
		{"GET", "/api/nope", 404, "NOT_FOUND"},
		{"GET", "/api/people/1/extra", 404, "NOT_FOUND"},
		{"DELETE", "/api/people", 405, "METHOD_NOT_ALLOWED"},
		{"PUT", "/api/people/1", 405, "METHOD_NOT_ALLOWED"},
		{"PUT", "/api/draws", 405, "METHOD_NOT_ALLOWED"},
		{"GET", "/api/draws/1", 405, "METHOD_NOT_ALLOWED"},
		{"DELETE", "/api/sounds", 405, "METHOD_NOT_ALLOWED"},
		{"PUT", "/api/sounds/a.mp3", 405, "METHOD_NOT_ALLOWED"},
	}
	for _, c := range cases {
		status, out := e.object(c.method, c.path, "")
		if status != c.status || out["error"] != c.code {
			t.Errorf("%s %s: status %d body %v, want %d %s", c.method, c.path, status, out, c.status, c.code)
		}
	}
}
