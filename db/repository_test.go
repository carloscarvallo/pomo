package db

import (
	"io"
	"log"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	m.Run()
}

func newTestRepo(t *testing.T) *SessionRepo {
	t.Helper()
	db, err := sqlx.Open("sqlite", ":memory:")
	require.NoError(t, err)
	require.NoError(t, createSchema(db))
	t.Cleanup(func() { db.Close() })
	return NewSessionRepo(db)
}

func TestGetTodayBreakCount(t *testing.T) {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)

	tests := []struct {
		name     string
		sessions []Session
		want     int
	}{
		{
			name:     "empty db returns 0",
			sessions: nil,
			want:     0,
		},
		{
			name: "only work sessions today returns 0",
			sessions: []Session{
				{Type: string(WorkSession), Duration: 25 * time.Minute, StartedAt: now},
				{Type: string(WorkSession), Duration: 25 * time.Minute, StartedAt: now},
			},
			want: 0,
		},
		{
			name: "break sessions today are counted",
			sessions: []Session{
				{Type: string(BreakSession), Duration: 5 * time.Minute, StartedAt: now},
				{Type: string(BreakSession), Duration: 5 * time.Minute, StartedAt: now},
				{Type: string(WorkSession), Duration: 25 * time.Minute, StartedAt: now},
			},
			want: 2,
		},
		{
			name: "break sessions from yesterday are not counted",
			sessions: []Session{
				{Type: string(BreakSession), Duration: 5 * time.Minute, StartedAt: yesterday},
				{Type: string(BreakSession), Duration: 5 * time.Minute, StartedAt: yesterday},
			},
			want: 0,
		},
		{
			name: "only today's breaks counted when mixed with yesterday",
			sessions: []Session{
				{Type: string(BreakSession), Duration: 5 * time.Minute, StartedAt: yesterday},
				{Type: string(BreakSession), Duration: 5 * time.Minute, StartedAt: now},
				{Type: string(WorkSession), Duration: 25 * time.Minute, StartedAt: now},
			},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestRepo(t)

			for _, s := range tt.sessions {
				err := repo.CreateSession(s.StartedAt, s.Duration, SessionType(s.Type))
				require.NoError(t, err)
			}

			got, err := repo.GetTodayBreakCount()
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
