package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDrawCooldownLastsTenSecondsAfterTheSpinEnds(t *testing.T) {
	if drawCooldown != 10*time.Second {
		t.Fatalf("drawCooldown = %v, want 10s", drawCooldown)
	}
	e := newEnv(t)
	e.secret = 0
	ids := e.addPeople("Ana", "Bia")
	if status, out := e.draw(600, 0, ids...); status != 201 || out["spinDurationMs"].(float64) != 3000 {
		t.Fatalf("first draw: status %d body %v", status, out)
	}
	e.advance(2999 * time.Millisecond)
	status, out := e.draw(600, 0, ids...)
	assertError(t, status, out, 409, "SPIN_IN_PROGRESS")
	steps := []struct {
		advance time.Duration
		retry   float64
	}{
		{time.Millisecond, 10000},
		{4 * time.Second, 6000},
		{5999 * time.Millisecond, 1},
	}
	for _, s := range steps {
		e.advance(s.advance)
		status, out = e.draw(600, 0, ids...)
		assertError(t, status, out, 429, "DRAW_COOLDOWN")
		if out["retryAfterMs"] != s.retry {
			t.Fatalf("retryAfterMs = %v, want %v", out["retryAfterMs"], s.retry)
		}
	}
	if draws := e.list("/api/draws"); len(draws) != 1 {
		t.Fatalf("refused draws were recorded: %v", draws)
	}
	e.advance(time.Millisecond)
	if status, out = e.draw(600, 0, ids...); status != 201 {
		t.Fatalf("draw exactly 10s after the spin ended: status %d body %v", status, out)
	}
	if draws := e.list("/api/draws"); len(draws) != 2 {
		t.Fatalf("got %d draws, want 2", len(draws))
	}
}

func TestDrawCooldownIsNotExtendedByRefusedAttempts(t *testing.T) {
	e := newEnv(t)
	e.secret = 0
	ids := e.addPeople("Ana", "Bia")
	e.draw(600, 0, ids...)
	e.advance(3 * time.Second)
	for i := range 5 {
		e.advance(time.Second)
		if status, out := e.draw(600, 0, ids...); status != 429 {
			t.Fatalf("attempt %d: status %d body %v, want 429", i, status, out)
		}
	}
	e.advance(5 * time.Second)
	if status, out := e.draw(600, 0, ids...); status != 201 {
		t.Fatalf("ten seconds after the spin ended: status %d body %v", status, out)
	}
}

func TestDrawCooldownAnswersWithRetryAfterHeader(t *testing.T) {
	e := newEnv(t)
	e.secret = 0
	ids := e.addPeople("Ana", "Bia")
	e.draw(600, 0, ids...)
	e.advance(3*time.Second + 2500*time.Millisecond)
	req := httptest.NewRequest("POST", "/api/draws", strings.NewReader(drawBody(600, 0, ids...)))
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	assertError(t, rec.Code, out, 429, "DRAW_COOLDOWN")
	if got := rec.Header().Get("Retry-After"); got != "8" {
		t.Fatalf("Retry-After = %q, want 8 (7.5s rounded up)", got)
	}
	if out["retryAfterMs"] != float64(7500) {
		t.Fatalf("retryAfterMs = %v, want 7500", out["retryAfterMs"])
	}
}

func TestFirstDrawEverHasNoCooldown(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia")
	if status, out := e.draw(1000, 0, ids...); status != 201 {
		t.Fatalf("first draw: status %d body %v", status, out)
	}
}

func TestCooldownStartsWhenEachSpinModeEnds(t *testing.T) {
	for _, mode := range spinModes {
		t.Run(mode, func(t *testing.T) {
			e := newEnv(t)
			ids := e.addPeople("Ana", "Bia", "Caio")
			e.mode = mode
			status, out := e.draw(1300, 0, ids...)
			if status != 201 || out["spinMode"] != mode {
				t.Fatalf("status %d body %v, want 201 with spinMode %s", status, out, mode)
			}
			e.advance(time.Duration(out["spinDurationMs"].(float64))*time.Millisecond - time.Millisecond)
			status, out = e.draw(1300, 0, ids...)
			assertError(t, status, out, 409, "SPIN_IN_PROGRESS")
			e.advance(time.Millisecond)
			status, out = e.draw(1300, 0, ids...)
			assertError(t, status, out, 429, "DRAW_COOLDOWN")
			e.advance(drawCooldown)
			if status, out = e.draw(1300, 0, ids...); status != 201 {
				t.Fatalf("after the cooldown: status %d body %v, want 201", status, out)
			}
		})
	}
}
