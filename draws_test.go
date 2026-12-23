package main

import (
	"fmt"
	"math"
	"net/http"
	"sort"
	"sync"
	"testing"
	"time"
)

const testHour = time.Hour

func near(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestDrawResponseGrowsWithReleaseVelocity(t *testing.T) {
	e := newEnv(t)
	e.secret = 100
	ids := e.addPeople("Ana", "Bia")
	status, slow := e.draw(360, 0, ids...)
	if status != 201 {
		t.Fatalf("slow draw: status %d body %v", status, slow)
	}
	e.advance(testHour)
	status, fast := e.draw(3600, 0, ids...)
	if status != 201 {
		t.Fatalf("fast draw: status %d body %v", status, fast)
	}
	if !near(slow["totalRotation"].(float64), 316) || !near(fast["totalRotation"].(float64), 21700) {
		t.Fatalf("totalRotation slow %v fast %v, want 316 and 21700", slow["totalRotation"], fast["totalRotation"])
	}
	if fast["spinDurationMs"].(float64) <= slow["spinDurationMs"].(float64) {
		t.Fatalf("spinDurationMs slow %v fast %v, want fast > slow", slow["spinDurationMs"], fast["spinDurationMs"])
	}
}

func TestVelocityAbove3600IsClamped(t *testing.T) {
	e := newEnv(t)
	e.secret = 0
	ids := e.addPeople("Ana", "Bia")
	for _, v := range []float64{5000, -5000, 3601} {
		status, out := e.draw(v, 0, ids...)
		want := math.Copysign(21600, v)
		if status != 201 || !near(out["totalRotation"].(float64), want) {
			t.Fatalf("velocity %v: status %d totalRotation %v, want %v", v, status, out["totalRotation"], want)
		}
		e.advance(testHour)
	}
	status, out := e.draw(3600, 0, ids...)
	if status != 201 || !near(out["totalRotation"].(float64), 21600) {
		t.Fatalf("velocity 3600: status %d totalRotation %v, want 21600", status, out["totalRotation"])
	}
}

func TestVelocityBelow180Returns400AndRecordsNothing(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia")
	for _, v := range []float64{179.9, 0, -100, -179.9} {
		status, out := e.draw(v, 0, ids...)
		assertError(t, status, out, 400, "INVALID_VELOCITY")
	}
	if draws := e.list("/api/draws"); len(draws) != 0 {
		t.Fatalf("draws were recorded: %v", draws)
	}
	status, out := e.draw(180, 0, ids...)
	if status != 201 {
		t.Fatalf("velocity 180: status %d body %v", status, out)
	}
}

func TestDrawResponseHasNoSecretField(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia")
	status, out := e.draw(1000, 0, ids...)
	if status != 201 {
		t.Fatalf("status %d body %v", status, out)
	}
	keys := make([]string, 0, len(out))
	for k := range out {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	want := []string{"drawnAt", "id", "personId", "personName", "spinDurationMs", "spinMode", "totalRotation"}
	if fmt.Sprint(keys) != fmt.Sprint(want) {
		t.Fatalf("response keys %v, want %v", keys, want)
	}
}

func TestDrawWinnerIsSectorUnderPointer(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia", "Caio", "Dani")
	e.secret = 60
	status, out := e.draw(600, 0, ids...)
	if status != 201 || out["personId"].(float64) != float64(ids[0]) || out["personName"] != "Ana" {
		t.Fatalf("secret 60: status %d body %v, want Ana", status, out)
	}
	e.advance(testHour)
	e.secret = 160
	status, out = e.draw(600, 0, ids...)
	if status != 201 || out["personId"].(float64) != float64(ids[3]) || out["personName"] != "Dani" {
		t.Fatalf("secret 160: status %d body %v, want Dani", status, out)
	}
	draws := e.list("/api/draws")
	if len(draws) != 2 || draws[0]["personId"] != out["personId"] || draws[0]["personName"] != "Dani" {
		t.Fatalf("history %v does not match the draw %v", draws, out)
	}
}

func TestDrawIgnoresExtraBodyFields(t *testing.T) {
	e := newEnv(t)
	e.secret = 60
	ids := e.addPeople("Ana", "Bia", "Caio", "Dani")
	body := fmt.Sprintf(`{"releaseVelocity":600,"restAngle":0,"participantIds":[%d,%d,%d,%d],"winnerId":%d,"personId":%d,"totalRotation":123,"secret":200}`, ids[0], ids[1], ids[2], ids[3], ids[3], ids[3])
	status, out := e.object("POST", "/api/draws", body)
	if status != 201 || out["personId"].(float64) != float64(ids[0]) || !near(out["totalRotation"].(float64), 660) {
		t.Fatalf("status %d body %v, want winner %d and totalRotation 660", status, out, ids[0])
	}
}

func TestDrawRejectsChangedParticipants(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia", "Caio")
	lists := [][]int64{{ids[0], ids[1]}, {ids[2], ids[1], ids[0]}, {ids[0], ids[1], ids[2], 999}}
	for _, list := range lists {
		status, out := e.draw(1000, 0, list...)
		assertError(t, status, out, 409, "PARTICIPANTS_CHANGED")
	}
	if draws := e.list("/api/draws"); len(draws) != 0 {
		t.Fatalf("draws were recorded: %v", draws)
	}
}

func TestDrawNeedsTwoActivePeople(t *testing.T) {
	e := newEnv(t)
	status, out := e.draw(1000, 0, []int64{}...)
	assertError(t, status, out, 422, "NOT_ENOUGH_PEOPLE")
	id := e.addPerson("Ana")
	status, out = e.draw(1000, 0, id)
	assertError(t, status, out, 422, "NOT_ENOUGH_PEOPLE")
	if draws := e.list("/api/draws"); len(draws) != 0 {
		t.Fatalf("draws were recorded: %v", draws)
	}
}

func TestDrawRefusedWhileSpinInProgress(t *testing.T) {
	e := newEnv(t)
	e.secret = 0
	ids := e.addPeople("Ana", "Bia")
	status, out := e.draw(600, 0, ids...)
	if status != 201 || out["spinDurationMs"].(float64) != 3000 {
		t.Fatalf("first draw: status %d body %v, want spinDurationMs 3000", status, out)
	}
	e.advance(2999 * time.Millisecond)
	status, out = e.draw(600, 0, ids...)
	assertError(t, status, out, 409, "SPIN_IN_PROGRESS")
	e.advance(time.Millisecond)
	status, out = e.draw(600, 0, ids...)
	assertError(t, status, out, 429, "DRAW_COOLDOWN")
	e.advance(drawCooldown)
	status, out = e.draw(600, 0, ids...)
	if status != 201 {
		t.Fatalf("draw after the cooldown: status %d body %v", status, out)
	}
	if draws := e.list("/api/draws"); len(draws) != 2 {
		t.Fatalf("got %d draws, want 2", len(draws))
	}
}

func TestConcurrentDrawsCreateExactlyOne(t *testing.T) {
	e := newEnv(t)
	e.secret = 0
	ids := e.addPeople("Ana", "Bia", "Caio")
	const workers = 8
	statuses := make([]int, workers)
	errors := make([]any, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			code, raw := e.do("POST", "/api/draws", drawBody(1000, 0, ids...))
			statuses[i] = code
			errors[i] = string(raw)
		}(i)
	}
	close(start)
	wg.Wait()
	created, refused := 0, 0
	for i, code := range statuses {
		switch code {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			refused++
			if errors[i] != `{"error":"SPIN_IN_PROGRESS"}`+"\n" && errors[i] != `{"error":"SPIN_IN_PROGRESS"}` {
				t.Errorf("409 body %q, want SPIN_IN_PROGRESS", errors[i])
			}
		default:
			t.Errorf("unexpected status %d body %v", code, errors[i])
		}
	}
	if created != 1 || refused != workers-1 {
		t.Fatalf("created %d refused %d, want 1 and %d", created, refused, workers-1)
	}
	if draws := e.list("/api/draws"); len(draws) != 1 {
		t.Fatalf("got %d draws recorded, want 1", len(draws))
	}
}

func TestDrawRejectsInvalidBody(t *testing.T) {
	e := newEnv(t)
	e.addPeople("Ana", "Bia")
	bodies := []string{
		`{}`,
		`not json`,
		`{"releaseVelocity":"fast","restAngle":0,"participantIds":[1,2]}`,
		`{"releaseVelocity":null,"restAngle":0,"participantIds":[1,2]}`,
		`{"restAngle":0,"participantIds":[1,2]}`,
		`{"releaseVelocity":1000,"participantIds":[1,2]}`,
		`{"releaseVelocity":1000,"restAngle":"x","participantIds":[1,2]}`,
		`{"releaseVelocity":1000,"restAngle":0}`,
		`{"releaseVelocity":1000,"restAngle":0,"participantIds":null}`,
		`{"releaseVelocity":1000,"restAngle":0,"participantIds":["a","b"]}`,
		`{"releaseVelocity":1000,"restAngle":0,"participantIds":[1.5,2]}`,
		`{"releaseVelocity":1000,"restAngle":0,"participantIds":"1,2"}`,
	}
	for _, body := range bodies {
		status, out := e.object("POST", "/api/draws", body)
		if status != 400 || out["error"] != "INVALID_BODY" {
			t.Errorf("body %s: status %d out %v, want 400 INVALID_BODY", body, status, out)
		}
	}
	if draws := e.list("/api/draws"); len(draws) != 0 {
		t.Fatalf("draws were recorded: %v", draws)
	}
}

func TestListDrawsNewestFirstLimit10(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia")
	base := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	for i := 1; i <= 12; i++ {
		at := base.Add(time.Duration(i) * time.Minute)
		if i == 12 {
			at = base.Add(11 * time.Minute)
		}
		stamp := at.Format("2006-01-02T15:04:05.000Z")
		if _, err := e.store.db.Exec(`INSERT INTO draws(id, person_id, drawn_at, release_velocity, rest_angle, total_rotation, spin_ends_at) VALUES (?, ?, ?, 1000, 0, 1000, ?)`, i, ids[i%2], stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"/api/draws", "/api/draws?limit=10"} {
		draws := e.list(path)
		got := make([]float64, 0, len(draws))
		for _, d := range draws {
			got = append(got, d["id"].(float64))
		}
		if fmt.Sprint(got) != "[12 11 10 9 8 7 6 5 4 3]" {
			t.Fatalf("%s ids %v, want [12 11 10 9 8 7 6 5 4 3]", path, got)
		}
	}
	first := e.list("/api/draws")[0]
	if first["drawnAt"] != "2026-10-01T09:11:00.000Z" || first["personName"] != "Ana" || first["personId"].(float64) != float64(ids[0]) {
		t.Fatalf("first row %v", first)
	}
}

func TestDeactivatedPersonStaysInHistory(t *testing.T) {
	e := newEnv(t)
	e.secret = 60
	ids := e.addPeople("Ana", "Bia", "Caio")
	status, out := e.draw(600, 0, ids...)
	if status != 201 || out["personName"] != "Ana" {
		t.Fatalf("status %d body %v, want Ana", status, out)
	}
	e.setActive(ids[0], false)
	draws := e.list("/api/draws")
	if len(draws) != 1 || draws[0]["personName"] != "Ana" {
		t.Fatalf("history %v lost the deactivated person", draws)
	}
}

func TestDrawsRoutesAreImmutable(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia")
	status, out := e.draw(1000, 0, ids...)
	if status != 201 {
		t.Fatalf("status %d body %v", status, out)
	}
	for _, method := range []string{"PATCH", "DELETE"} {
		for _, id := range []string{"1", "999"} {
			code, out := e.object(method, "/api/draws/"+id, `{}`)
			if code != 405 || out["error"] != "METHOD_NOT_ALLOWED" {
				t.Errorf("%s /api/draws/%s: status %d body %v, want 405 METHOD_NOT_ALLOWED", method, id, code, out)
			}
		}
	}
	if draws := e.list("/api/draws"); len(draws) != 1 {
		t.Fatalf("draws changed: %v", draws)
	}
}

func TestDrawRejectsRestAngleOutsideOneTurn(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia", "Caio")
	for _, rest := range []float64{-0.001, 360, 361, 720, 1e17, 1e20, -1e20, 1e300} {
		status, out := e.draw(1000, rest, ids...)
		assertError(t, status, out, 400, "INVALID_ANGLE")
	}
	if draws := e.list("/api/draws"); len(draws) != 0 {
		t.Fatalf("draws were recorded: %v", draws)
	}
	for _, rest := range []float64{0, 359.999} {
		e.advance(testHour)
		if status, out := e.draw(1000, rest, ids...); status != 201 {
			t.Fatalf("restAngle %v: status %d body %v", rest, status, out)
		}
	}
}

func TestDrawRejectsRestAngleThatIsNotAFiniteNumber(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia")
	for _, literal := range []string{"NaN", "Infinity", "-Infinity", "1e999", `"1e20"`, "null"} {
		body := `{"releaseVelocity":1000,"restAngle":` + literal + `,"participantIds":[` + itoa(ids[0]) + `,` + itoa(ids[1]) + `]}`
		status, out := e.object("POST", "/api/draws", body)
		assertError(t, status, out, 400, "INVALID_BODY")
	}
	if draws := e.list("/api/draws"); len(draws) != 0 {
		t.Fatalf("draws were recorded: %v", draws)
	}
}

func TestNoClientInputPinsTheWinner(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia", "Caio", "Dani", "Eva", "Fabi")
	for _, rest := range []float64{0, 123.4, 359.999} {
		for _, velocity := range []float64{180, 1300, 3600, -180, -1300, -3600} {
			winners := map[string]bool{}
			for k := 0; k < 6; k++ {
				e.secret = float64(k)*60 + 30
				e.advance(time.Minute)
				status, out := e.draw(velocity, rest, ids...)
				if status != 201 {
					t.Fatalf("rest %v velocity %v secret %v: status %d body %v", rest, velocity, e.secret, status, out)
				}
				winners[out["personName"].(string)] = true
			}
			if len(winners) != 6 {
				t.Errorf("rest %v velocity %v: secrets spread over the turn gave %d winners, want 6", rest, velocity, len(winners))
			}
		}
	}
}

func TestDrawUsesTheRequestedModeAndDrawsOneOtherwise(t *testing.T) {
	e := newEnv(t)
	ids := e.addPeople("Ana", "Bia")
	e.mode = modeReverse
	draw := func(mode string) (int, map[string]any) {
		return e.object("POST", "/api/draws", mustJSON(map[string]any{"releaseVelocity": 1300, "restAngle": 0, "participantIds": ids, "spinMode": mode}))
	}
	for _, c := range []struct{ asked, want string }{
		{modeNormal, modeNormal}, {modeTurbo, modeTurbo}, {modeRespin, modeRespin}, {modeReverse, modeReverse}, {"", modeReverse},
	} {
		if status, out := draw(c.asked); status != 201 || out["spinMode"] != c.want {
			t.Fatalf("asked %q: status %d body %v, want spinMode %s", c.asked, status, out, c.want)
		}
		e.advance(time.Minute)
	}
	before := len(e.list("/api/draws"))
	status, out := draw("foguete")
	assertError(t, status, out, 400, "INVALID_MODE")
	if after := len(e.list("/api/draws")); after != before {
		t.Fatalf("refused draw changed the history from %d to %d", before, after)
	}
}
