package getters

import (
	"lrcsnc/internal/lyrics/formats"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
	"os"
	"path"
	"strings"
)

type LRCFile struct{}

func (LRCFile) Get(songFilePath string) (lyricStruct.LyricsData, error) {
	songExt := path.Ext(songFilePath)
	songFilePath, _ = strings.CutSuffix(songFilePath, songExt)

	lrc, err := os.ReadFile(songFilePath + ".lrc")
	if err != nil {
		return lyricStruct.New(), err
	}

	data, err := formats.Formats[types.LyricsFormatLRC].ConvertFrom(string(lrc))
	if err != nil {
		return lyricStruct.New(), err
	}

	return data, nil
}
