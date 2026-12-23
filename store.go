package main

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	timeLayout   = "2006-01-02T15:04:05.000Z"
	drawCooldown = 10 * time.Second
)

type CooldownError struct {
	RetryAfter time.Duration
}

func (e *CooldownError) Error() string {
	return "draw cooldown"
}

var (
	ErrNameTaken           = errors.New("name taken")
	ErrNotFound            = errors.New("not found")
	ErrNotEnoughPeople     = errors.New("not enough active people")
	ErrSpinInProgress      = errors.New("spin in progress")
	ErrParticipantsChanged = errors.New("participants changed")
)

const schema = `
CREATE TABLE IF NOT EXISTS people (
	id INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
	removed_at TEXT
);
CREATE UNIQUE INDEX IF NOT EXISTS people_name_unique ON people(name COLLATE NOCASE) WHERE removed_at IS NULL;
CREATE TABLE IF NOT EXISTS draws (
	id INTEGER PRIMARY KEY,
	person_id INTEGER NOT NULL REFERENCES people(id),
	drawn_at TEXT NOT NULL,
	release_velocity REAL NOT NULL,
	rest_angle REAL NOT NULL,
	total_rotation REAL NOT NULL,
	spin_ends_at TEXT NOT NULL
);
`

type Person struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type DrawRow struct {
	ID         int64  `json:"id"`
	PersonID   int64  `json:"personId"`
	PersonName string `json:"personName"`
	DrawnAt    string `json:"drawnAt"`
}

type DrawResult struct {
	DrawRow
	TotalRotation  float64 `json:"totalRotation"`
	SpinDurationMs int64   `json:"spinDurationMs"`
	SpinMode       string  `json:"spinMode"`
}

type DrawInput struct {
	Velocity       float64
	RestAngle      float64
	ParticipantIDs []int64
	Secret         float64
	Mode           string
	Now            time.Time
}

type Store struct {
	db *sql.DB
}

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_fk=true&_timeout=5000&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func migrate(db *sql.DB) error {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	rows, err := conn.QueryContext(ctx, `SELECT name FROM pragma_table_info('people')`)
	if err != nil {
		return err
	}
	columns := map[string]bool{}
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			rows.Close()
			return err
		}
		columns[column] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(columns) == 0 || columns["removed_at"] {
		return nil
	}
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(ctx, `PRAGMA foreign_keys = ON`) }()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	statements := []string{
		`CREATE TABLE people_new (id INTEGER PRIMARY KEY, name TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)), removed_at TEXT)`,
		`INSERT INTO people_new(id, name, active) SELECT id, name, active FROM people`,
		`DROP TABLE people`,
		`ALTER TABLE people_new RENAME TO people`,
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CreatePerson(name string) (Person, error) {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return Person{}, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT name FROM people WHERE removed_at IS NULL`)
	if err != nil {
		return Person{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var existing string
		if err := rows.Scan(&existing); err != nil {
			return Person{}, err
		}
		if strings.EqualFold(existing, name) {
			return Person{}, ErrNameTaken
		}
	}
	if err := rows.Err(); err != nil {
		return Person{}, err
	}
	rows.Close()
	res, err := tx.Exec(`INSERT INTO people(name) VALUES (?)`, name)
	if err != nil {
		return Person{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Person{}, err
	}
	if err := tx.Commit(); err != nil {
		return Person{}, err
	}
	return Person{ID: id, Name: name, Active: true}, nil
}

func (s *Store) ListPeople() ([]Person, error) {
	rows, err := s.db.Query(`SELECT id, name, active FROM people WHERE removed_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	people := make([]Person, 0)
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name, &p.Active); err != nil {
			return nil, err
		}
		people = append(people, p)
	}
	return people, rows.Err()
}

func (s *Store) SetActive(id int64, active bool) (Person, error) {
	res, err := s.db.Exec(`UPDATE people SET active = ? WHERE id = ? AND removed_at IS NULL`, active, id)
	if err != nil {
		return Person{}, err
	}
	if changed, err := res.RowsAffected(); err != nil {
		return Person{}, err
	} else if changed == 0 {
		return Person{}, ErrNotFound
	}
	var p Person
	err = s.db.QueryRow(`SELECT id, name, active FROM people WHERE id = ?`, id).Scan(&p.ID, &p.Name, &p.Active)
	return p, err
}

func (s *Store) RemovePerson(id int64, now time.Time) error {
	res, err := s.db.Exec(`UPDATE people SET removed_at = ? WHERE id = ? AND removed_at IS NULL`, now.UTC().Truncate(time.Millisecond).Format(timeLayout), id)
	if err != nil {
		return err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListDraws(limit int) ([]DrawRow, error) {
	rows, err := s.db.Query(`
		SELECT d.id, d.person_id, p.name, d.drawn_at
		FROM draws d JOIN people p ON p.id = d.person_id
		ORDER BY d.drawn_at DESC, d.id DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	draws := make([]DrawRow, 0)
	for rows.Next() {
		var d DrawRow
		if err := rows.Scan(&d.ID, &d.PersonID, &d.PersonName, &d.DrawnAt); err != nil {
			return nil, err
		}
		draws = append(draws, d)
	}
	return draws, rows.Err()
}

func (s *Store) CreateDraw(in DrawInput) (DrawResult, error) {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return DrawResult{}, err
	}
	defer tx.Rollback()
	active, err := activePeople(tx)
	if err != nil {
		return DrawResult{}, err
	}
	if len(active) < 2 {
		return DrawResult{}, ErrNotEnoughPeople
	}
	drawnAt := in.Now.UTC().Truncate(time.Millisecond)
	if err := checkCanDraw(tx, drawnAt); err != nil {
		return DrawResult{}, err
	}
	ids := make([]int64, len(active))
	for i, p := range active {
		ids[i] = p.ID
	}
	if !slices.Equal(ids, in.ParticipantIDs) {
		return DrawResult{}, ErrParticipantsChanged
	}
	velocity := clampVelocity(in.Velocity)
	total, duration := planSpin(in.Mode, velocity, in.Secret, len(active))
	winner := active[winnerIndex(in.RestAngle, total, len(active))]
	endsAt := drawnAt.Add(time.Duration(duration) * time.Millisecond)
	res, err := tx.Exec(`
		INSERT INTO draws(person_id, drawn_at, release_velocity, rest_angle, total_rotation, spin_ends_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		winner.ID, drawnAt.Format(timeLayout), velocity, in.RestAngle, total, endsAt.Format(timeLayout))
	if err != nil {
		return DrawResult{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return DrawResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return DrawResult{}, err
	}
	return DrawResult{
		DrawRow:        DrawRow{ID: id, PersonID: winner.ID, PersonName: winner.Name, DrawnAt: drawnAt.Format(timeLayout)},
		TotalRotation:  total,
		SpinDurationMs: duration,
		SpinMode:       in.Mode,
	}, nil
}

func activePeople(tx *sql.Tx) ([]Person, error) {
	rows, err := tx.Query(`SELECT id, name, active FROM people WHERE active = 1 AND removed_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var people []Person
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name, &p.Active); err != nil {
			return nil, err
		}
		people = append(people, p)
	}
	return people, rows.Err()
}

func checkCanDraw(tx *sql.Tx, now time.Time) error {
	var last sql.NullString
	if err := tx.QueryRow(`SELECT MAX(spin_ends_at) FROM draws`).Scan(&last); err != nil {
		return err
	}
	if !last.Valid {
		return nil
	}
	endsAt, err := time.Parse(timeLayout, last.String)
	if err != nil {
		return err
	}
	if now.Before(endsAt) {
		return ErrSpinInProgress
	}
	if wait := endsAt.Add(drawCooldown).Sub(now); wait > 0 {
		return &CooldownError{RetryAfter: wait}
	}
	return nil
}
