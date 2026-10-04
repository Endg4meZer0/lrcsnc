package formats

import (
	"lrcsnc/internal/lyrics/formats/lrc"
	"lrcsnc/internal/lyrics/formats/ttml"
	"lrcsnc/internal/pkg/types"
)

var Formats = map[types.LyricsFormat]LyricsFormat{
	types.LyricsFormatLRC:  lrc.Format{},
	types.LyricsFormatTTML: ttml.Format{},
}
