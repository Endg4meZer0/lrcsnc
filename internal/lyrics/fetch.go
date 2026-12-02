package lyrics

import (
	"errors"
	"fmt"
	"strings"

	"lrcsnc/internal/cache"
	errs "lrcsnc/internal/lyrics/errors"
	"lrcsnc/internal/lyrics/providers"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/event"
	"lrcsnc/internal/pkg/global"
	"lrcsnc/internal/pkg/log"
	"lrcsnc/internal/pkg/types"
	"lrcsnc/internal/server"
)

// Fetch retrieves the lyrics data for the current song.
// It first checks if caching is enabled and attempts to retrieve the lyrics from the cache.
// If the lyrics are not found in the cache, it fetches the lyrics from the configured lyrics provider.
// If the lyrics are successfully retrieved and caching is enabled, it stores the lyrics in the cache.
func Fetch() (lyricStruct.LyricsData, error) {
	global.Player.M.Lock()
	song := global.Player.P.Song
	global.Player.M.Unlock()

	log.Debug("lyrics/fetch", fmt.Sprintf("Fetching lyrics for song %v - %v", strings.Join(song.Metadata.Artists, ", "), song.Metadata.Title))

	// yea i'm not covering this with mutexes good luck timing this out future me
	if global.Config.C.Cache.Enabled {
		cachedData, cacheState := cache.StorageInstance.Fetch(&song)
		if cacheState == cache.CacheStateActive {
			log.Debug("lyrics/fetch", "Cache hit; using cached data.")
			return cachedData, nil
		}
	}

	log.Debug("lyrics/fetch", "Trying to fetch lyrics using providers...")

	go server.EmitEvent(event.Event{
		Type: event.EventTypeLyricsDataChanged,
		Data: event.EventTypeLyricsDataChangedData{
			Data: lyricStruct.LyricsData{
				Lyrics: nil,
				State:  types.LyricsStateLoading,
				Agents: make(map[uint]string),
			},
		},
	})

	var lyrData lyricStruct.LyricsData
	lyrData.State = types.LyricsStateNotFound
	var providerFound types.LyricsProviderType
	for _, provider := range global.Config.C.Lyrics.Providers {
		log.Debug("lyrics/fetch", fmt.Sprintf("Now using provider \"%v\"", provider))
		res, err := providers.Providers[provider].Get(song)
		if err != nil {
			if errors.Is(err, errs.NotFound) {
				log.Debug("lyrics/fetch", "The lyrics, unfortunately, were not found")
			} else {
				log.Error("lyrics/fetch", fmt.Sprintf("Could not get the lyrics: %s", err))
			}

			continue
		}

		if res.State == types.LyricsStateSyncedWord || res.State == types.LyricsStateSyncedLine || res.State == types.LyricsStateInstrumental {
			log.Debug("lyrics/fetch", "Found synced lyrics (or an instrumental tag); skipping other providers")
			lyrData = res
			providerFound = provider
			break
		} else if res.State == types.LyricsStatePlain && lyrData.State != types.LyricsStatePlain {
			log.Debug("lyrics/fetch", "Found plain lyrics; saving in case nothing else will be found")
			lyrData = res
			providerFound = provider
		}
	}
	if lyrData.State == types.LyricsStateNotFound {
		return lyrData, errs.NotFound
	}

	log.Debug("lyrics/fetch", "Lyrics were successfully fetched")

	if global.Config.C.Cache.Enabled &&
		global.Config.C.Cache.StoreCondition.IsEnabledFor(lyrData.State) &&
		(providerFound != types.LyricsProviderLocal || providerFound == types.LyricsProviderLocal && global.Config.C.Lyrics.LocalProviderConfig.CacheInternally) {
		song.LyricsData = lyrData
		cache.StorageInstance.Store(&song)
	}

	return lyrData, nil
}
