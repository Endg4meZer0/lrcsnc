package lrc

import (
	"errors"
	lyricStruct "lrcsnc/internal/lyrics/struct"
)

type Format struct{}

func (Format) ConvertFrom(data string) (lyricStruct.LyricsData, error) {
	lrcType := DetectLrcFormat(data)
	switch lrcType {
	case LRCFormatSynced:
		return convertSynced(data)
	case LRCFormatPlain:
		return convertPlain(data)
	default:
		return lyricStruct.New(), errors.New("failed to detect LRC type")
	}
}
