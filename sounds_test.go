package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	mp3Header = "ID3\x03\x00\x00\x00\x00\x00\x00"
	wavHeader = "RIFF\x00\x00\x00\x00WAVEfmt "
	oggHeader = "OggS\x00\x02\x00\x00"
)

func (e *env) upload(filename, content string) (int, map[string]any) {
	e.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", filename)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		e.t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		e.t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/sounds", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (e *env) soundFiles() []string {
	e.t.Helper()
	entries, err := os.ReadDir(e.soundsDir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestDefaultSoundsDirIsNextToBinary(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(filepath.Dir(exe), "sons"); cfg.soundsDir != want {
		t.Fatalf("default sounds dir %q, want %q", cfg.soundsDir, want)
	}
	cfg, err = parseConfig([]string{"-sounds", "/tmp/outros"})
	if err != nil || cfg.soundsDir != "/tmp/outros" {
		t.Fatalf("-sounds override: %q (err %v)", cfg.soundsDir, err)
	}
}

func TestListSoundsIsEmptyArrayWhenFolderIsMissing(t *testing.T) {
	e := newEnv(t)
	status, raw := e.do("GET", "/api/sounds", "")
	if status != 200 || strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("got status %d body %q, want 200 []", status, raw)
	}
}

func TestUploadSoundSavesFileAndListsItSorted(t *testing.T) {
	e := newEnv(t)
	status, out := e.upload("Fanfarra Legal.MP3", mp3Header+"dados")
	if status != 201 || out["file"] != "Fanfarra Legal.mp3" || out["name"] != "Fanfarra Legal" {
		t.Fatalf("got status %d body %v", status, out)
	}
	if status, out = e.upload("bateria.wav", wavHeader); status != 201 {
		t.Fatalf("wav: status %d body %v", status, out)
	}
	if status, out = e.upload("coral.ogg", oggHeader); status != 201 {
		t.Fatalf("ogg: status %d body %v", status, out)
	}
	saved, err := os.ReadFile(filepath.Join(e.soundsDir, "Fanfarra Legal.mp3"))
	if err != nil || string(saved) != mp3Header+"dados" {
		t.Fatalf("saved file %q (err %v)", saved, err)
	}
	var got []string
	for _, item := range e.list("/api/sounds") {
		got = append(got, item["file"].(string)+"|"+item["name"].(string))
	}
	want := []string{"bateria.wav|bateria", "coral.ogg|coral", "Fanfarra Legal.mp3|Fanfarra Legal"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("list %v, want %v", got, want)
	}
}

func TestListSoundsIgnoresOtherFilesAndFolders(t *testing.T) {
	e := newEnv(t)
	if err := os.MkdirAll(filepath.Join(e.soundsDir, "pasta.mp3"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.soundsDir, "notas.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.soundsDir, "ok.wav"), []byte(wavHeader), 0o644); err != nil {
		t.Fatal(err)
	}
	items := e.list("/api/sounds")
	if len(items) != 1 || items[0]["file"] != "ok.wav" {
		t.Fatalf("list %v, want only ok.wav", items)
	}
}

func TestServeSoundReturnsTheFile(t *testing.T) {
	e := newEnv(t)
	e.upload("Fanfarra Legal.mp3", mp3Header+"dados")
	status, body := e.do("GET", "/api/sounds/"+url.PathEscape("Fanfarra Legal.mp3"), "")
	if status != 200 || string(body) != mp3Header+"dados" {
		t.Fatalf("got status %d body %q", status, body)
	}
}

func TestServeSoundRefusesAnythingOutsideTheLibrary(t *testing.T) {
	e := newEnv(t)
	if err := os.MkdirAll(e.soundsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.soundsDir, "notas.txt"), []byte("segredo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(e.soundsDir), "fora.mp3"), []byte(mp3Header), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/sounds/nao-existe.mp3", "/api/sounds/notas.txt", "/api/sounds/..%2Ffora.mp3", "/api/sounds/%2e%2e%2Ffora.mp3"} {
		status, body := e.do("GET", path, "")
		if status == 200 || strings.Contains(string(body), "segredo") || strings.Contains(string(body), "ID3") {
			t.Errorf("GET %s: status %d body %q, want a refusal", path, status, body)
		}
	}
	status, out := e.object("GET", "/api/sounds/nao-existe.mp3", "")
	assertError(t, status, out, 404, "NOT_FOUND")
}

func TestUploadSoundRejectsWrongTypeOrContent(t *testing.T) {
	e := newEnv(t)
	cases := []struct{ filename, content string }{
		{"a.txt", "texto"},
		{"a.mp3", "isto não é áudio"},
		{"a.mp3", wavHeader},
		{"a.wav", mp3Header},
		{"a.ogg", wavHeader},
		{"a", mp3Header},
	}
	for _, c := range cases {
		status, out := e.upload(c.filename, c.content)
		assertError(t, status, out, 415, "INVALID_SOUND")
	}
	if files := e.soundFiles(); len(files) != 0 {
		t.Fatalf("nothing should be saved, got %v", files)
	}
}

func TestUploadSoundRejectsInvalidNameAndDuplicate(t *testing.T) {
	e := newEnv(t)
	for _, filename := range []string{".mp3", "!!!.mp3", "   .wav", strings.Repeat("a", 51) + ".mp3"} {
		status, out := e.upload(filename, mp3Header)
		assertError(t, status, out, 400, "INVALID_NAME")
	}
	if status, out := e.upload(strings.Repeat("é", 50)+".mp3", mp3Header); status != 201 {
		t.Fatalf("50 accented characters: status %d body %v", status, out)
	}
	e.upload("coral.mp3", mp3Header+"original")
	status, out := e.upload("coral.mp3", mp3Header+"outro")
	assertError(t, status, out, 409, "NAME_TAKEN")
	saved, err := os.ReadFile(filepath.Join(e.soundsDir, "coral.mp3"))
	if err != nil || string(saved) != mp3Header+"original" {
		t.Fatalf("duplicate must not overwrite, got %q (err %v)", saved, err)
	}
}

func TestUploadSoundKeepsFileInsideTheFolderWithCleanName(t *testing.T) {
	e := newEnv(t)
	status, out := e.upload("../../etc/pass wd!.mp3", mp3Header)
	if status != 201 || out["file"] != "pass wd.mp3" {
		t.Fatalf("got status %d body %v", status, out)
	}
	if files := e.soundFiles(); len(files) != 1 || files[0] != "pass wd.mp3" {
		t.Fatalf("files %v, want only pass wd.mp3 inside the folder", files)
	}
}

func TestUploadSoundLimitIsFiveMegabytes(t *testing.T) {
	e := newEnv(t)
	exact := mp3Header + strings.Repeat("a", maxSoundBytes-len(mp3Header))
	if status, out := e.upload("exato.mp3", exact); status != 201 {
		t.Fatalf("exactly 5 MiB: status %d body %v", status, out)
	}
	status, out := e.upload("grande.mp3", exact+"a")
	assertError(t, status, out, 413, "SOUND_TOO_LARGE")
	status, out = e.upload("enorme.mp3", mp3Header+strings.Repeat("a", maxSoundBytes+maxBodyBytes))
	assertError(t, status, out, 413, "SOUND_TOO_LARGE")
	if files := e.soundFiles(); len(files) != 1 || files[0] != "exato.mp3" {
		t.Fatalf("files %v, want only exato.mp3", files)
	}
}

func TestUploadSoundRejectsBodyWithoutFile(t *testing.T) {
	e := newEnv(t)
	req := httptest.NewRequest("POST", "/api/sounds", strings.NewReader("não é multipart"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	assertError(t, rec.Code, out, 400, "INVALID_BODY")
}
