package main

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxSoundBytes = 5 << 20

var soundTypes = map[string]string{
	".mp3": "audio/mpeg",
	".wav": "audio/wave",
	".ogg": "application/ogg",
}

type sound struct {
	File string `json:"file"`
	Name string `json:"name"`
}

func soundExt(file string) (string, bool) {
	ext := strings.ToLower(filepath.Ext(file))
	_, ok := soundTypes[ext]
	return ext, ok
}

func cleanSoundName(raw string) string {
	base := filepath.Base(raw)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	var name strings.Builder
	for _, r := range base {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' {
			name.WriteRune(r)
		}
	}
	return strings.TrimSpace(name.String())
}

func (a *api) listSounds(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(a.soundsDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		internalError(w, err)
		return
	}
	sounds := []sound{}
	for _, entry := range entries {
		if _, ok := soundExt(entry.Name()); ok && entry.Type().IsRegular() {
			sounds = append(sounds, sound{File: entry.Name(), Name: strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))})
		}
	}
	sort.SliceStable(sounds, func(i, j int) bool {
		return strings.ToLower(sounds[i].Name) < strings.ToLower(sounds[j].Name)
	})
	writeJSON(w, http.StatusOK, sounds)
}

func (a *api) serveSound(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if _, ok := soundExt(file); !ok || strings.ContainsAny(file, `/\`) {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	files := os.DirFS(a.soundsDir)
	if info, err := fs.Stat(files, file); err != nil || !info.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	http.ServeFileFS(w, r, files, file)
}

func (a *api) createSound(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSoundBytes+maxBodyBytes)
	if err := r.ParseMultipartForm(maxSoundBytes); err != nil {
		if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig {
			writeError(w, http.StatusRequestEntityTooLarge, "SOUND_TOO_LARGE")
			return
		}
		writeError(w, http.StatusBadRequest, "INVALID_BODY")
		return
	}
	upload, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY")
		return
	}
	defer upload.Close()
	name := cleanSoundName(header.Filename)
	if length := utf8.RuneCountInString(name); length < 1 || length > maxNameLength {
		writeError(w, http.StatusBadRequest, "INVALID_NAME")
		return
	}
	ext, ok := soundExt(header.Filename)
	if !ok {
		writeError(w, http.StatusUnsupportedMediaType, "INVALID_SOUND")
		return
	}
	data, err := io.ReadAll(io.LimitReader(upload, maxSoundBytes+1))
	if err != nil {
		internalError(w, err)
		return
	}
	if len(data) > maxSoundBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "SOUND_TOO_LARGE")
		return
	}
	if http.DetectContentType(data) != soundTypes[ext] {
		writeError(w, http.StatusUnsupportedMediaType, "INVALID_SOUND")
		return
	}
	if err := os.MkdirAll(a.soundsDir, 0o755); err != nil {
		internalError(w, err)
		return
	}
	path := filepath.Join(a.soundsDir, name+ext)
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		writeError(w, http.StatusConflict, "NAME_TAKEN")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	_, err = out.Write(data)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sound{File: name + ext, Name: name})
}
