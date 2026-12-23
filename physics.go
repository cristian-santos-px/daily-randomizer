package main

import (
	"crypto/rand"
	"encoding/binary"
	"math"
)

const (
	minVelocity     = 180.0
	maxVelocity     = 3600.0
	frictionDivisor = 600.0
	durationFactor  = 3.0

	modeNormal  = "normal"
	modeTurbo   = "turbo"
	modeRespin  = "respin"
	modeReverse = "reverse"

	turboAccelMs   = 5000
	turboBrakeMs   = 800
	turboGain      = 6000.0
	respinRotation = 540.0
	respinMs       = 3500
	reverseMs      = 1500
)

var spinModes = []string{modeNormal, modeTurbo, modeRespin, modeReverse}

func clampVelocity(v float64) float64 {
	if math.Abs(v) > maxVelocity {
		return math.Copysign(maxVelocity, v)
	}
	return v
}

func totalRotation(v, secret float64) float64 {
	return math.Copysign(v*v/frictionDivisor+secret, v)
}

func spinDurationMs(total, v float64) int64 {
	return int64(math.Round(durationFactor * math.Abs(total) / math.Abs(v) * 1000))
}

func turboRotation(base, v float64) float64 {
	start := math.Abs(v)
	peak := start + turboGain
	distance := (start+peak)/2*turboAccelMs/1000 + peak/2*turboBrakeMs/1000
	turns := max(math.Ceil((distance-math.Abs(base))/360), 0)
	return base + math.Copysign(turns*360, v)
}

func planSpin(mode string, v, secret float64, n int) (float64, int64) {
	base := totalRotation(v, secret)
	switch mode {
	case modeTurbo:
		return turboRotation(base, v), turboAccelMs + turboBrakeMs
	case modeRespin:
		return base + math.Copysign(respinRotation, v), spinDurationMs(base, v) + respinMs
	case modeReverse:
		overshoot := base + math.Copysign(360/float64(n), v)
		return base, spinDurationMs(overshoot, v) + reverseMs
	default:
		return base, spinDurationMs(base, v)
	}
}

func winnerIndex(restAngle, total float64, n int) int {
	theta := math.Mod(math.Mod(restAngle, 360)+total, 360)
	if theta < 0 {
		theta += 360
	}
	offset := math.Mod(360-theta, 360)
	index := int(math.Floor(offset / (360 / float64(n))))
	return min(max(index, 0), n-1)
}

func cryptoSecret() float64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return float64(binary.BigEndian.Uint64(b[:])>>11) / (1 << 53) * 360
}

func cryptoMode() string {
	return spinModes[int(cryptoSecret()/360*float64(len(spinModes)))]
}
