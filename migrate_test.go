package main

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenStoreMigratesDatabaseWithoutRemovedAt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	statements := []string{
		`CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE COLLATE NOCASE, active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)))`,
		`CREATE TABLE draws (id INTEGER PRIMARY KEY, person_id INTEGER NOT NULL REFERENCES people(id), drawn_at TEXT NOT NULL, release_velocity REAL NOT NULL, rest_angle REAL NOT NULL, total_rotation REAL NOT NULL, spin_ends_at TEXT NOT NULL)`,
		`INSERT INTO people(id, name, active) VALUES (1, 'Ana', 1), (2, 'Bia', 0)`,
		`INSERT INTO draws(id, person_id, drawn_at, release_velocity, rest_angle, total_rotation, spin_ends_at) VALUES (1, 1, '2026-10-01T09:00:00.000Z', 1000, 0, 1000, '2026-10-01T09:00:02.000Z')`,
	}
	for _, statement := range statements {
		if _, err := old.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	old.Close()
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore on an old database: %v", err)
	}
	defer store.Close()
	people, err := store.ListPeople()
	if err != nil || len(people) != 2 || people[0].Name != "Ana" || !people[0].Active || people[1].Name != "Bia" || people[1].Active {
		t.Fatalf("people after migration: %v (err %v)", people, err)
	}
	draws, err := store.ListDraws(10)
	if err != nil || len(draws) != 1 || draws[0].PersonName != "Ana" {
		t.Fatalf("draws after migration: %v (err %v)", draws, err)
	}
	if err := store.RemovePerson(1, time.Now()); err != nil {
		t.Fatal(err)
	}
	again, err := store.CreatePerson("Ana")
	if err != nil || again.ID == 1 {
		t.Fatalf("re-register after removal: %v (err %v)", again, err)
	}
	draws, err = store.ListDraws(10)
	if err != nil || len(draws) != 1 || draws[0].PersonName != "Ana" {
		t.Fatalf("history after removal: %v (err %v)", draws, err)
	}
}
