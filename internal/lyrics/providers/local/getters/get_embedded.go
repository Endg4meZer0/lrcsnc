package getters

import (
	"lrcsnc/internal/lyrics/formats"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
	"os"

	"github.com/dhowden/tag"
)

type Embedded struct{}

func (Embedded) Get(songFilePath string) (lyricStruct.LyricsData, error) {
	f, err := os.OpenFile(songFilePath, os.O_RDONLY, 0o644)
	if err != nil {
		return lyricStruct.New(), err
	}
	md, err := tag.ReadFrom(f)
	if err != nil {
		return lyricStruct.New(), err
	}
	// I believe tags are only used to save LRC-style lyrics,
	// but if I'm proven wrong this will need a redo
	data, err := formats.Formats[types.LyricsFormatLRC].ConvertFrom(md.Lyrics())
	if err != nil {
		return lyricStruct.New(), err
	}

	return data, nil
}
