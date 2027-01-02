// Package format contains helper functions for making telemetry data more human readable
package format

import (
	"fmt"
)

func LapTimeToString(ms uint32) string {
	minutes := ms / 60000
	seconds := float64(ms%60000) / 1000
	return fmt.Sprintf("%d:%06.3f", minutes, seconds)
}
