package local

import (
	"lrcsnc/internal/lyrics/providers/local/getters"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
)

type Getter interface {
	// Get is a separate layer between local provider and formats
	Get(songFilePath string) (lyricStruct.LyricsData, error)
}

var Getters = map[types.LocalLyricsSource]Getter{
	types.LocalLyricsSourceEmbedded: getters.Embedded{},
	types.LocalLyricsSourceLRC:      getters.LRCFile{},
	types.LocalLyricsSourceTTML:     getters.TTMLFile{},
}
