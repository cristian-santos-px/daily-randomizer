package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

type env struct {
	t         *testing.T
	store     *Store
	handler   http.Handler
	now       time.Time
	secret    float64
	mode      string
	soundsDir string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	store, err := OpenStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	e := &env{t: t, store: store, mode: modeNormal, now: time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC), soundsDir: filepath.Join(t.TempDir(), "sons")}
	e.handler = NewHandler(store, func() float64 { return e.secret }, func() string { return e.mode }, func() time.Time { return e.now }, e.soundsDir)
	return e
}

func (e *env) do(method, path, body string) (int, []byte) {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func (e *env) object(method, path, body string) (int, map[string]any) {
	e.t.Helper()
	status, raw := e.do(method, path, body)
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		e.t.Fatalf("%s %s: body %q is not a JSON object: %v", method, path, raw, err)
	}
	return status, out
}

func (e *env) list(path string) []map[string]any {
	e.t.Helper()
	status, raw := e.do("GET", path, "")
	if status != 200 {
		e.t.Fatalf("GET %s: status %d, body %q", path, status, raw)
	}
	var out []map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		e.t.Fatalf("GET %s: body %q is not a JSON array: %v", path, raw, err)
	}
	return out
}

func (e *env) addPerson(name string) int64 {
	e.t.Helper()
	status, out := e.object("POST", "/api/people", mustJSON(map[string]any{"name": name}))
	if status != 201 {
		e.t.Fatalf("POST /api/people %q: status %d, body %v", name, status, out)
	}
	return int64(out["id"].(float64))
}

func (e *env) addPeople(names ...string) []int64 {
	e.t.Helper()
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		ids = append(ids, e.addPerson(name))
	}
	return ids
}

func (e *env) setActive(id int64, active bool) {
	e.t.Helper()
	status, out := e.object("PATCH", "/api/people/"+itoa(id), mustJSON(map[string]any{"active": active}))
	if status != 200 {
		e.t.Fatalf("PATCH person %d: status %d, body %v", id, status, out)
	}
}

func (e *env) draw(velocity, rest float64, ids ...int64) (int, map[string]any) {
	e.t.Helper()
	return e.object("POST", "/api/draws", drawBody(velocity, rest, ids...))
}

func (e *env) advance(d time.Duration) {
	e.now = e.now.Add(d)
}

func mustJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func drawBody(velocity, rest float64, ids ...int64) string {
	return mustJSON(map[string]any{"releaseVelocity": velocity, "restAngle": rest, "participantIds": ids})
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func assertError(t *testing.T, status int, out map[string]any, wantStatus int, wantCode string) {
	t.Helper()
	if status != wantStatus || out["error"] != wantCode {
		t.Fatalf("got status %d body %v, want status %d error %q", status, out, wantStatus, wantCode)
	}
}
