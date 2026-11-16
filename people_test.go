package main

import (
	"database/sql"
	"strings"
	"testing"
)

func TestCreatePersonReturns201AndTrimmedName(t *testing.T) {
	e := newEnv(t)
	status, out := e.object("POST", "/api/people", `{"name":"  Ana  "}`)
	if status != 201 || out["name"] != "Ana" || out["active"] != true || out["id"].(float64) < 1 {
		t.Fatalf("got status %d body %v", status, out)
	}
	people := e.list("/api/people")
	if len(people) != 1 || people[0]["name"] != "Ana" || people[0]["id"] != out["id"] {
		t.Fatalf("GET /api/people = %v", people)
	}
	status, out = e.object("POST", "/api/people", mustJSON(map[string]any{"name": strings.Repeat("a", 50)}))
	if status != 201 {
		t.Fatalf("name with 50 characters: status %d body %v", status, out)
	}
}

func TestCreatePersonRejectsInvalidName(t *testing.T) {
	e := newEnv(t)
	names := []string{"", "   ", strings.Repeat("a", 51), strings.Repeat("é", 51)}
	for _, name := range names {
		status, out := e.object("POST", "/api/people", mustJSON(map[string]any{"name": name}))
		assertError(t, status, out, 400, "INVALID_NAME")
	}
	status, out := e.object("POST", "/api/people", mustJSON(map[string]any{"name": strings.Repeat("é", 50)}))
	if status != 201 {
		t.Fatalf("50 accented characters: status %d body %v", status, out)
	}
	if people := e.list("/api/people"); len(people) != 1 {
		t.Fatalf("only the valid name should exist, got %v", people)
	}
}

func TestCreatePersonRejectsDuplicateIgnoringCase(t *testing.T) {
	e := newEnv(t)
	e.addPerson("Ana")
	for _, name := range []string{"ana", "  ANA "} {
		status, out := e.object("POST", "/api/people", mustJSON(map[string]any{"name": name}))
		assertError(t, status, out, 409, "NAME_TAKEN")
	}
	if people := e.list("/api/people"); len(people) != 1 {
		t.Fatalf("got %v", people)
	}
}

func TestPatchPersonActiveToggles(t *testing.T) {
	e := newEnv(t)
	id := e.addPerson("Ana")
	status, out := e.object("PATCH", "/api/people/"+itoa(id), `{"active":false}`)
	if status != 200 || out["active"] != false || out["name"] != "Ana" {
		t.Fatalf("deactivate: status %d body %v", status, out)
	}
	if people := e.list("/api/people"); people[0]["active"] != false {
		t.Fatalf("after deactivate got %v", people)
	}
	status, out = e.object("PATCH", "/api/people/"+itoa(id), `{"active":true}`)
	if status != 200 || out["active"] != true {
		t.Fatalf("activate: status %d body %v", status, out)
	}
}

func TestDeactivatedPersonLeavesDrawParticipants(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia", "Caio")
	e.setActive(ids[1], false)
	status, out := e.draw(1000, 0, ids...)
	assertError(t, status, out, 409, "PARTICIPANTS_CHANGED")
	status, out = e.draw(1000, 0, ids[0], ids[2])
	if status != 201 {
		t.Fatalf("draw among active people: status %d body %v", status, out)
	}
	if out["personId"].(float64) == float64(ids[1]) {
		t.Fatalf("inactive person was drawn: %v", out)
	}
	e.advance(testHour)
	e.setActive(ids[1], true)
	status, out = e.draw(1000, 0, ids...)
	if status != 201 {
		t.Fatalf("draw after reactivation: status %d body %v", status, out)
	}
}

func TestPatchUnknownPersonReturns404(t *testing.T) {
	e := newEnv(t)
	for _, id := range []string{"999", "abc"} {
		status, out := e.object("PATCH", "/api/people/"+id, `{"active":false}`)
		assertError(t, status, out, 404, "NOT_FOUND")
	}
}

func TestPatchInvalidActiveReturns400(t *testing.T) {
	e := newEnv(t)
	id := e.addPerson("Ana")
	for _, body := range []string{`{"active":"yes"}`, `{"active":1}`, `{"active":null}`, `{}`, `not json`} {
		status, out := e.object("PATCH", "/api/people/"+itoa(id), body)
		assertError(t, status, out, 400, "INVALID_BODY")
	}
	if people := e.list("/api/people"); people[0]["active"] != true {
		t.Fatalf("person changed by an invalid request: %v", people)
	}
}

func TestDeletePersonSoftDeletes(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia", "Caio", "Dani")
	e.setActive(ids[1], false)
	for _, id := range ids[:2] {
		status, raw := e.do("DELETE", "/api/people/"+itoa(id), "")
		if status != 204 || len(raw) != 0 {
			t.Fatalf("DELETE person %d: status %d body %q, want 204 and empty body", id, status, raw)
		}
	}
	people := e.list("/api/people")
	if len(people) != 2 || people[0]["name"] != "Caio" || people[1]["name"] != "Dani" {
		t.Fatalf("GET /api/people = %v, want only Caio and Dani", people)
	}
	status, out := e.draw(1000, 0, ids...)
	assertError(t, status, out, 409, "PARTICIPANTS_CHANGED")
	status, out = e.draw(1000, 0, ids[2], ids[3])
	if status != 201 {
		t.Fatalf("draw among the remaining people: status %d body %v", status, out)
	}
}

func TestDeleteOrPatchUnknownOrRemovedPersonReturns404(t *testing.T) {
	e := newEnv(t)
	for _, id := range []string{"999", "abc"} {
		status, out := e.object("DELETE", "/api/people/"+id, "")
		assertError(t, status, out, 404, "NOT_FOUND")
	}
	id := e.addPerson("Ana")
	status, _ := e.do("DELETE", "/api/people/"+itoa(id), "")
	if status != 204 {
		t.Fatalf("first DELETE: status %d, want 204", status)
	}
	status, out := e.object("DELETE", "/api/people/"+itoa(id), "")
	assertError(t, status, out, 404, "NOT_FOUND")
	status, out = e.object("PATCH", "/api/people/"+itoa(id), `{"active":true}`)
	assertError(t, status, out, 404, "NOT_FOUND")
}

func TestRemovedPersonKeepsHistory(t *testing.T) {
	e := newEnv(t)
	e.secret = 60
	ids := e.addPeople("Ana", "Bia")
	status, out := e.draw(600, 0, ids...)
	if status != 201 || out["personName"] != "Ana" {
		t.Fatalf("draw: status %d body %v, want Ana", status, out)
	}
	if status, _ := e.do("DELETE", "/api/people/"+itoa(ids[0]), ""); status != 204 {
		t.Fatalf("DELETE: status %d, want 204", status)
	}
	draws := e.list("/api/draws")
	if len(draws) != 1 || draws[0]["personName"] != "Ana" || draws[0]["personId"].(float64) != float64(ids[0]) {
		t.Fatalf("history %v lost the removed person", draws)
	}
}

func TestRemovedPersonRowStaysInDatabase(t *testing.T) {
	e := newEnv(t)
	id := e.addPerson("Ana")
	if status, _ := e.do("DELETE", "/api/people/"+itoa(id), ""); status != 204 {
		t.Fatalf("DELETE: status %d, want 204", status)
	}
	var name string
	var removedAt sql.NullString
	if err := e.store.db.QueryRow(`SELECT name, removed_at FROM people WHERE id = ?`, id).Scan(&name, &removedAt); err != nil {
		t.Fatal(err)
	}
	if name != "Ana" || !removedAt.Valid || removedAt.String != "2026-10-29T12:00:00.000Z" {
		t.Fatalf("row name %q removed_at %v, want Ana removed at 2026-10-29T12:00:00.000Z", name, removedAt)
	}
}

func TestRemovedNameCanBeRegisteredAgain(t *testing.T) {
	e := newEnv(t)
	first := e.addPerson("Ana")
	if status, _ := e.do("DELETE", "/api/people/"+itoa(first), ""); status != 204 {
		t.Fatalf("DELETE: status %d, want 204", status)
	}
	status, out := e.object("POST", "/api/people", `{"name":"Ana"}`)
	if status != 201 || out["id"].(float64) == float64(first) {
		t.Fatalf("re-register: status %d body %v, want 201 with a new id", status, out)
	}
	status, out = e.object("POST", "/api/people", `{"name":"ana"}`)
	assertError(t, status, out, 409, "NAME_TAKEN")
	if people := e.list("/api/people"); len(people) != 1 {
		t.Fatalf("got %v, want only the new Ana", people)
	}
}
