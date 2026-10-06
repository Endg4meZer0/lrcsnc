package formats

import lyricStruct "lrcsnc/internal/lyrics/struct"

type LyricsFormat interface {
	ConvertFrom(data string) (lyricStruct.LyricsData, error)
}
