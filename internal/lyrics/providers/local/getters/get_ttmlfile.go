package getters

import (
	"lrcsnc/internal/lyrics/formats"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
	"os"
	"path"
	"strings"
)

type TTMLFile struct{}

func (TTMLFile) Get(songFilePath string) (lyricStruct.LyricsData, error) {
	songExt := path.Ext(songFilePath)
	songFilePath, _ = strings.CutSuffix(songFilePath, songExt)

	ttml, err := os.ReadFile(songFilePath + ".ttml")
	if err != nil {
		return lyricStruct.New(), err
	}

	data, err := formats.Formats[types.LyricsFormatTTML].ConvertFrom(string(ttml))
	if err != nil {
		return lyricStruct.New(), err
	}

	return data, nil
}
