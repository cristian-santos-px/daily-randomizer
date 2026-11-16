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
)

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
