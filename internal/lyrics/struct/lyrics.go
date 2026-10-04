package lyricStruct

import "lrcsnc/internal/pkg/types"

type LyricsData struct {
	Lyrics Lyrics
	State  types.LyricsState
	Agents map[uint]string
}

func New() LyricsData {
	return LyricsData{
		Lyrics: nil,
		State:  types.LyricsStateUnknown,
		Agents: make(map[uint]string),
	}
}
