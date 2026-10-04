package types

type LyricsFormat string

const (
	LyricsFormatLRC  = "lrc"
	LyricsFormatTTML = "ttml"
)

type LyricsState byte

const (
	LyricsStateSyncedWord LyricsState = iota
	LyricsStateSyncedLine
	LyricsStatePlain
	LyricsStateInstrumental
	LyricsStateNotFound
	LyricsStateLoading
	LyricsStateUnknown
)

var lyricsStateStrings = map[LyricsState]string{
	LyricsStateSyncedWord:   "synced-word",
	LyricsStateSyncedLine:   "synced-line",
	LyricsStatePlain:        "plain",
	LyricsStateInstrumental: "instrumental",
	LyricsStateNotFound:     "not-found",
	LyricsStateLoading:      "loading",
	LyricsStateUnknown:      "unknown",
}

func (l LyricsState) String() string {
	return lyricsStateStrings[l]
}

func (l LyricsState) ToCacheStoreCondition() CacheStoreConditionType {
	switch l {
	case LyricsStateSyncedWord, LyricsStateSyncedLine:
		return CacheStoreConditionSynced
	case LyricsStatePlain:
		return CacheStoreConditionPlain
	case LyricsStateInstrumental:
		return CacheStoreConditionInstrumental
	default:
		return CacheStoreConditionNone
	}
}
