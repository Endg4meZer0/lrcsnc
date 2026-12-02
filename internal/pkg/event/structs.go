package event

import (
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
	playerStruct "lrcsnc/internal/player/struct"
)

type EventTypeActiveWordChangedData struct {
	// Index is the index of the new active word among
	// the array of words in the line.
	Index int
	// TimeUntilEnd is calculated here using just the timing
	// of the current word and the next word (in seconds).
	TimeUntilEnd float64
	// Resync represents if a resynchronization happened
	// server-side. The client itself should decide onto
	// how to update the active lyric based on this and
	// lyric itself (e. g. if it changed due to resync).
	Resync bool
}

type EventTypeActiveLineChangedData struct {
	// Key is the ID of the new active line.
	Key uint
}

type EventTypeSongChangedData struct {
	Metadata playerStruct.SongMetadata
}

type EventTypePlayerChangedData struct {
	Name string
}

type EventTypePlaybackStatusChangedData struct {
	PlaybackStatus types.PlaybackStatus
}

type EventTypeRateChangedData struct {
	Rate float64
}

type EventTypeLyricsDataChangedData struct {
	Data lyricStruct.LyricsData
}

type EventTypeOverwriteRequiredData struct {
	Overwrite string
}

type EventTypeServerClosedData struct{}
