package main

import (
	"math"
	"testing"
)

func TestTotalRotationFormula(t *testing.T) {
	cases := []struct {
		velocity, secret, want float64
	}{
		{600, 0, 600},
		{600, 100, 700},
		{-600, 100, -700},
		{180, 0, 54},
		{3600, 359.5, 21959.5},
	}
	for _, c := range cases {
		got := totalRotation(c.velocity, c.secret)
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("totalRotation(%v, %v) = %v, want %v", c.velocity, c.secret, got, c.want)
		}
	}
}

func TestSpinDurationFormula(t *testing.T) {
	cases := []struct {
		total, velocity float64
		want            int64
	}{
		{2000, 1000, 6000},
		{-1100, -1000, 3300},
		{13319.5, 3600, 11100},
	}
	for _, c := range cases {
		if got := spinDurationMs(c.total, c.velocity); got != c.want {
			t.Errorf("spinDurationMs(%v, %v) = %d, want %d", c.total, c.velocity, got, c.want)
		}
	}
}

func TestDefaultSecretIsInRangeAndVaries(t *testing.T) {
	seen := map[float64]bool{}
	min, max := 360.0, 0.0
	for i := 0; i < 2000; i++ {
		s := cryptoSecret()
		if s < 0 || s >= 360 {
			t.Fatalf("cryptoSecret() = %v, want [0, 360)", s)
		}
		seen[s] = true
		min = math.Min(min, s)
		max = math.Max(max, s)
	}
	if len(seen) < 1900 || min > 10 || max < 350 {
		t.Fatalf("2000 samples gave %d distinct values, min %v, max %v", len(seen), min, max)
	}
}

func TestWinnerIndex(t *testing.T) {
	cases := []struct {
		name        string
		rest, total float64
		n, want     int
	}{
		{"sem rotação cai no setor 0", 0, 0, 4, 0},
		{"90 graus horário cai no setor 3", 0, 90, 4, 3},
		{"limite exato pertence ao setor seguinte", 0, 270, 4, 1},
		{"sentido anti-horário no limite", 0, -90, 4, 1},
		{"três setores perto da volta completa", 10, 355, 3, 2},
		{"dois setores no meio da volta", 0, 180, 2, 1},
		{"voltas inteiras voltam ao setor 0", 0, 5760, 4, 0},
		{"anti-horário com muitas voltas", 45, -3600, 4, 3},
	}
	for _, c := range cases {
		if got := winnerIndex(c.rest, c.total, c.n); got != c.want {
			t.Errorf("%s: winnerIndex(%v, %v, %d) = %d, want %d", c.name, c.rest, c.total, c.n, got, c.want)
		}
	}
}

func TestWinnerIndexLetsTheSecretDecideForAnyRestAngle(t *testing.T) {
	for _, rest := range []float64{0, 123.4, 1e15, 1e17, 1e18, 1e20, -1e20, 1e300, -1e300, math.MaxFloat64} {
		winners := map[int]bool{}
		for k := 0; k < 6; k++ {
			winners[winnerIndex(rest, totalRotation(1300, float64(k)*60+30), 6)] = true
		}
		if len(winners) != 6 {
			t.Errorf("restAngle %v: secrets spread over the turn reached %d of 6 sectors", rest, len(winners))
		}
	}
}

func TestWinnerIndexKeepsTheMeaningOfRestAngleInsideOneTurn(t *testing.T) {
	for _, rest := range []float64{0, 45, 123.4, 359.999} {
		for _, total := range []float64{0, 90, 1234.5, -90, -3600} {
			shifted := winnerIndex(rest+360*1000, total, 7)
			if got := winnerIndex(rest, total, 7); got != shifted {
				t.Errorf("rest %v total %v: %d, but a thousand extra turns gave %d", rest, total, got, shifted)
			}
		}
	}
}

func TestPlanSpin(t *testing.T) {
	cases := []struct {
		mode         string
		velocity     float64
		wantTotal    float64
		wantDuration int64
	}{
		{modeNormal, 600, 700, 3500},
		{modeNormal, -600, -700, 3500},
		{modeTurbo, 600, 20860, 5800},
		{modeTurbo, -600, -20860, 5800},
		{modeRespin, 600, 1240, 7000},
		{modeRespin, -600, -1240, 7000},
		{modeReverse, 600, 700, 5450},
		{modeReverse, -600, -700, 5450},
	}
	for _, c := range cases {
		total, duration := planSpin(c.mode, c.velocity, 100, 4)
		if math.Abs(total-c.wantTotal) > 1e-9 || duration != c.wantDuration {
			t.Errorf("planSpin(%s, %v) = %v, %d, want %v, %d", c.mode, c.velocity, total, duration, c.wantTotal, c.wantDuration)
		}
	}
}

func TestEverySpinModeGivesEveryoneTheSameChance(t *testing.T) {
	const perPerson = 100
	for _, mode := range spinModes {
		for _, n := range []int{2, 3, 10} {
			for _, velocity := range []float64{180, 1300, 3600, -180, -1300, -3600} {
				wins := make([]int, n)
				for k := 0; k < n*perPerson; k++ {
					secret := (float64(k) + 0.5) * 360 / float64(n*perPerson)
					total, _ := planSpin(mode, velocity, secret, n)
					wins[winnerIndex(12.3, total, n)]++
				}
				for i, got := range wins {
					if got < perPerson-1 || got > perPerson+1 {
						t.Errorf("%s n %d velocity %v: person %d won %d times, want %d", mode, n, velocity, i, got, perPerson)
					}
				}
			}
		}
	}
}

func TestCryptoModeSpreadsEvenly(t *testing.T) {
	seen := map[string]int{}
	for i := 0; i < 8000; i++ {
		seen[cryptoMode()]++
	}
	for _, mode := range spinModes {
		if seen[mode] < 1700 || seen[mode] > 2300 {
			t.Errorf("mode %s came up %d times in 8000, want about 2000", mode, seen[mode])
		}
	}
	if len(seen) != len(spinModes) {
		t.Errorf("got modes %v, want only %v", seen, spinModes)
	}
}
