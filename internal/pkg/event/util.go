package event

import (
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
	playerStruct "lrcsnc/internal/player/struct"
)

func MakeDefaultEvent(et EventType) (e Event) {
	e.Type = et

	switch et {
	case EventTypePlayerChanged:
		e.Data = EventTypePlayerChangedData{
			Name: "",
		}
	case EventTypeRateChanged:
		e.Data = EventTypeRateChangedData{
			Rate: 1.00,
		}
	case EventTypeSongChanged:
		e.Data = EventTypeSongChangedData{
			Metadata: playerStruct.SongMetadata{
				Title:        "",
				Artists:      []string{},
				Album:        "",
				AlbumArtists: []string{},
				AlbumArt:     "",
				Url:          "",
				Duration:     0.0,
			},
		}
	case EventTypePlaybackStatusChanged:
		e.Data = EventTypePlaybackStatusChangedData{
			PlaybackStatus: types.PlaybackStatusStopped,
		}
	case EventTypeLyricsDataChanged:
		e.Data = EventTypeLyricsDataChangedData{
			Data: lyricStruct.New(),
		}
	case EventTypeActiveLineChanged:
		e.Data = EventTypeActiveLineChangedData{
			Key: 0,
		}
	case EventTypeActiveWordChanged:
		e.Data = EventTypeActiveWordChangedData{
			Index:        -1,
			TimeUntilEnd: 0.0,
			Resync:       false,
		}
	case EventTypeOverwriteRequired:
		e.Data = EventTypeOverwriteRequiredData{
			Overwrite: "",
		}
	}

	return
}
