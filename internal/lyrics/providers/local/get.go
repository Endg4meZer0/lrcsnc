package local

import (
	"fmt"
	errs "lrcsnc/internal/lyrics/errors"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/global"
	"lrcsnc/internal/pkg/log"
	"lrcsnc/internal/pkg/types"
	playerStruct "lrcsnc/internal/player/struct"
	"strings"
)

func (l Provider) Get(song playerStruct.Song) (lyricStruct.LyricsData, error) {
	var res lyricStruct.LyricsData = lyricStruct.LyricsData{State: types.LyricsStateNotFound}

	if song.Metadata.Url == "" ||
		strings.HasPrefix(song.Metadata.Url, "http://") ||
		strings.HasPrefix(song.Metadata.Url, "https://") {
		log.Debug("lyrics/providers/local/get", "Skipping local provider; the song is played online or has no URL field in metadata.")
		return res, errs.NotFound
	}

	songPath, _ := strings.CutPrefix(song.Metadata.Url, "file://")

	for _, source := range global.Config.C.Lyrics.LocalProviderConfig.Sources {
		log.Debug("lyrics/providers/local/get", fmt.Sprintf("Trying \"%s\" source...", source))
		data, err := Getters[source].Get(songPath)
		if err != nil {
			log.Debug("lyrics/providers/local/get", fmt.Sprintf("Error when getting lyrics using \"%s\" source: %s", source, err))
			continue
		}
		res = data
		return res, nil
	}

	// If nothing is found, return a not found state
	return res, errs.NotFound
}
