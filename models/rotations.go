package models

import (
	"time"
)

// Rotations (Roll, Pitch, Yaw)
type Rotations struct {
	Roll, Pitch, Yaw float64
	Time             time.Time
}
