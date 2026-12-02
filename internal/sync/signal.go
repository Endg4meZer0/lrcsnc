package sync

import (
	"fmt"
	"lrcsnc/internal/output/server"
	"lrcsnc/internal/pkg/event"
	"lrcsnc/internal/pkg/global"
	"lrcsnc/internal/pkg/log"
	"lrcsnc/internal/pkg/types"
	"lrcsnc/internal/player/signals"
	playerStruct "lrcsnc/internal/player/struct"
)

func messageReceiver() {
	for msg := range signals.MessageChannel {
		log.Debug("sync/messageReceiver", fmt.Sprintf("Received message: %v", msg))
		switch msg.Type {
		case signals.SignalReady, signals.SignalPlayerChanged:
			go server.EmitEvent(event.Event{
				Type: event.EventTypePlayerChanged,
				Data: event.EventTypePlayerChangedData{
					Name: global.Player.P.Name,
				},
			})
			go server.EmitEvent(event.Event{
				Type: event.EventTypeSongChanged,
				Data: event.EventTypeSongChangedData{
					Metadata: global.Player.P.Song.Metadata,
				},
			})
			// FIXME: change to check for empty metadata
			if global.Player.P.PlaybackStatus != types.PlaybackStatusStopped {
				fetchLyrics()
			}
			go server.EmitEvent(event.Event{
				Type: event.EventTypePlaybackStatusChanged,
				Data: event.EventTypePlaybackStatusChangedData{
					PlaybackStatus: global.Player.P.PlaybackStatus,
				},
			})
		case signals.SignalSeeked:
			// On seeked signal we only update the position,
			//   and we're not sending any specific events
			//   to server...
			global.Player.M.Lock()
			global.Player.P.LastDetectedPosition = msg.Data.(float64) / 1000 / 1000
			global.Player.M.Unlock()
			// ...and, of course, ask for a position sync
			AskForPositionSync()
		case signals.SignalPlaybackStatusChanged:
			// If the playback status has changed...
			global.Player.M.Lock()
			global.Player.P.PlaybackStatus = msg.Data.(types.PlaybackStatus)
			// ...and if it's stopped then also reset the position
			if global.Player.P.PlaybackStatus == types.PlaybackStatusStopped {
				global.Player.P.LastDetectedPosition = 0
			}

			go server.EmitEvent(event.Event{
				Type: event.EventTypePlaybackStatusChanged,
				Data: event.EventTypePlaybackStatusChangedData{
					PlaybackStatus: global.Player.P.PlaybackStatus,
				},
			})

			global.Player.M.Unlock()

			// And ask for a position sync to be sure
			AskForPositionSync()

		case signals.SignalRateChanged:
			// If the rate has changed...
			global.Player.M.Lock()
			global.Player.P.Rate = msg.Data.(float64)
			go server.EmitEvent(event.Event{
				Type: event.EventTypeRateChanged,
				Data: event.EventTypeRateChangedData{
					Rate: global.Player.P.Rate,
				},
			})
			global.Player.M.Unlock()

			// ...we will absolutely ask for a sync, since the old sync is now invalid
			AskForPositionSync()

		case signals.SignalMetadataChanged:
			// If the metadata has changed...
			global.Player.M.Lock()
			global.Player.P.Song.Metadata = msg.Data.(playerStruct.SongMetadata)
			global.Player.P.Song.LyricsData.State = types.LyricsStateLoading
			global.Player.M.Unlock()

			// ...we need to fetch new lyrics
			fetchLyrics()

			// If the song changed (and we know it did),
			//   the position is 99.99% not the same anymore,
			//   so we can also ask for a position sync
			AskForPositionSync()
		}
	}
	log.Error("sync/messageReceiver", "The message channel was closed. What happened?")
}
