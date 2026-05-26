package ui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestShouldRecord(t *testing.T) {
	tests := []struct {
		name           string
		elapsed        time.Duration
		isShortSession bool
		force          bool
		want           bool
	}{
		{"natural completion records", 25 * time.Minute, false, false, true},
		{"too short without force does not record", 500 * time.Millisecond, false, false, false},
		{"skip with zero elapsed records", 0, false, true, true},
		{"quit with partial elapsed records", 5 * time.Second, false, true, true},
		{"short session is never recorded", 25 * time.Minute, true, false, false},
		{"short session is never recorded even with force", 25 * time.Minute, true, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shouldRecord(tt.elapsed, tt.isShortSession, tt.force)
			assert.Equal(t, tt.want, got)
		})
	}
}
