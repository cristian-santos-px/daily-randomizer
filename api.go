package main

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed web
var webFiles embed.FS

const (
	defaultHistoryLimit = 10
	maxHistoryLimit     = 100
	maxNameLength       = 50
	maxBodyBytes        = 1 << 16
)

type api struct {
	store     *Store
	secret    func() float64
	mode      func() string
	now       func() time.Time
	soundsDir string
}

func NewHandler(store *Store, secret func() float64, mode func() string, now func() time.Time, soundsDir string) http.Handler {
	a := &api{store: store, secret: secret, mode: mode, now: now, soundsDir: soundsDir}
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/people", a.listPeople)
	mux.HandleFunc("POST /api/people", a.createPerson)
	mux.HandleFunc("PATCH /api/people/{id}", a.patchPerson)
	mux.HandleFunc("DELETE /api/people/{id}", a.removePerson)
	mux.HandleFunc("/api/people", methodNotAllowed("GET", "POST"))
	mux.HandleFunc("/api/people/{id}", methodNotAllowed("PATCH", "DELETE"))
	mux.HandleFunc("GET /api/draws", a.listDraws)
	mux.HandleFunc("POST /api/draws", a.createDraw)
	mux.HandleFunc("/api/draws", methodNotAllowed("GET", "POST"))
	mux.HandleFunc("/api/draws/{id}", methodNotAllowed())
	mux.HandleFunc("GET /api/sounds", a.listSounds)
	mux.HandleFunc("POST /api/sounds", a.createSound)
	mux.HandleFunc("/api/sounds", methodNotAllowed("GET", "POST"))
	mux.HandleFunc("GET /api/sounds/{file}", a.serveSound)
	mux.HandleFunc("/api/sounds/{file}", methodNotAllowed("GET"))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
	})
	mux.HandleFunc("GET /{$}", page(web, "index.html"))
	mux.HandleFunc("GET /pessoas", page(web, "pessoas.html"))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(web)))
	return mux
}

func page(files fs.FS, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, name)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func methodNotAllowed(allowed ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if len(allowed) > 0 {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
		}
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
	}
}

func decodeBody(w http.ResponseWriter, r *http.Request, into any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY")
		return false
	}
	return true
}

func internalError(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR")
}

func (a *api) listPeople(w http.ResponseWriter, r *http.Request) {
	people, err := a.store.ListPeople()
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, people)
}

func (a *api) createPerson(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name *string `json:"name"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	name := ""
	if body.Name != nil {
		name = strings.TrimSpace(*body.Name)
	}
	if length := utf8.RuneCountInString(name); length < 1 || length > maxNameLength {
		writeError(w, http.StatusBadRequest, "INVALID_NAME")
		return
	}
	person, err := a.store.CreatePerson(name)
	if errors.Is(err, ErrNameTaken) {
		writeError(w, http.StatusConflict, "NAME_TAKEN")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, person)
}

func (a *api) patchPerson(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	var body struct {
		Active *bool `json:"active"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Active == nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY")
		return
	}
	person, err := a.store.SetActive(id, *body.Active)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, person)
}

func (a *api) removePerson(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	err = a.store.RemovePerson(id, a.now())
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) listDraws(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 {
		limit = defaultHistoryLimit
	}
	draws, err := a.store.ListDraws(min(limit, maxHistoryLimit))
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, draws)
}

func (a *api) createDraw(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ReleaseVelocity *float64 `json:"releaseVelocity"`
		RestAngle       *float64 `json:"restAngle"`
		ParticipantIDs  *[]int64 `json:"participantIds"`
		SpinMode        string   `json:"spinMode"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.ReleaseVelocity == nil || body.RestAngle == nil || body.ParticipantIDs == nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY")
		return
	}
	if math.Abs(*body.ReleaseVelocity) < minVelocity {
		writeError(w, http.StatusBadRequest, "INVALID_VELOCITY")
		return
	}
	if rest := *body.RestAngle; !(rest >= 0 && rest < 360) {
		writeError(w, http.StatusBadRequest, "INVALID_ANGLE")
		return
	}
	mode := body.SpinMode
	if mode == "" {
		mode = a.mode()
	}
	if !slices.Contains(spinModes, mode) {
		writeError(w, http.StatusBadRequest, "INVALID_MODE")
		return
	}
	result, err := a.store.CreateDraw(DrawInput{
		Velocity:       *body.ReleaseVelocity,
		RestAngle:      *body.RestAngle,
		ParticipantIDs: *body.ParticipantIDs,
		Secret:         a.secret(),
		Mode:           mode,
		Now:            a.now(),
	})
	if cooldown, ok := errors.AsType[*CooldownError](err); ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(cooldown.RetryAfter.Seconds()))))
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "DRAW_COOLDOWN", "retryAfterMs": cooldown.RetryAfter.Milliseconds()})
		return
	}
	switch {
	case errors.Is(err, ErrNotEnoughPeople):
		writeError(w, http.StatusUnprocessableEntity, "NOT_ENOUGH_PEOPLE")
	case errors.Is(err, ErrSpinInProgress):
		writeError(w, http.StatusConflict, "SPIN_IN_PROGRESS")
	case errors.Is(err, ErrParticipantsChanged):
		writeError(w, http.StatusConflict, "PARTICIPANTS_CHANGED")
	case err != nil:
		internalError(w, err)
	default:
		writeJSON(w, http.StatusCreated, result)
	}
}
