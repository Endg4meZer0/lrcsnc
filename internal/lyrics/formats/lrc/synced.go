package lrc

import (
	"cmp"
	"lrcsnc/internal/lyrics/errors"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/global"
	"lrcsnc/internal/pkg/types"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var timingRegexp = regexp.MustCompile(`(\[[0-9]{2}:[0-9]{2}.[0-9]{1,3}])+`)

type LrcSyncedLine struct {
	Timing float64
	Text   string
}
type LrcSyncedLines []LrcSyncedLine

func convertSynced(data string) (lyricStruct.LyricsData, error) {
	hasRepetitiveLyrics := false
	lines := strings.Split(data, "\n")

	lrcLines := make(LrcSyncedLines, 0, len(lines))

	for _, lyric := range lines {
		timings := timingRegexp.FindAllString(lyric, -1)
		if len(timings) == 0 {
			continue
		}

		for _, ts := range timings {
			lyric = strings.Replace(lyric, ts, "", 1)
		}
		lyric = strings.TrimSpace(lyric)

		hasRepetitiveLyrics = hasRepetitiveLyrics || len(timings) > 1

		for _, timingStr := range timings {
			timing, err := parseTiming(timingStr)
			if err != nil {
				return lyricStruct.New(), errors.TimingReadFail
			}

			if timing == -1 {
				continue
			}
			lrcLines = append(lrcLines, LrcSyncedLine{
				Timing: timing,
				Text:   lyric,
			})
		}
	}

	if hasRepetitiveLyrics {
		slices.SortFunc(lrcLines, func(i, j LrcSyncedLine) int {
			return cmp.Compare(i.Timing, j.Timing)
		})
	}

	out := lyricStruct.New()
	out.State = types.LyricsStateSyncedLine
	out.Agents = map[uint]string{1: ""}
	out.Lyrics = make(lyricStruct.Lyrics, 0, len(lrcLines))
	for i, line := range lrcLines {
		// Skip if the line is empty
		// (the end of the previous line is set to start of this)
		if len(strings.TrimSpace(line.Text)) == 0 {
			continue
		}
		isBg := strings.HasPrefix(line.Text, "(") && strings.HasSuffix(line.Text, ")")

		var end float64
		if i < len(lrcLines) {
			end = lrcLines[i+1].Timing
		} else {
			global.Player.M.Lock()
			end = global.Player.P.Song.Metadata.Duration
			global.Player.M.Unlock()
		}

		newLine := lyricStruct.Line{
			Words: []lyricStruct.Word{
				{
					Start:         lrcLines[i].Timing,
					End:           end,
					Text:          lrcLines[i].Text,
					HasSpaceAfter: false,
				},
			},
			Tags: lyricStruct.LineTags{
				Key:           uint(i + 1),
				IsBg:          isBg,
				Agent:         1,
				Translations:  nil,
				Romanizations: nil,
				Other:         nil,
			},
		}

		out.Lyrics = append(out.Lyrics, newLine)
	}

	return out, nil
}

func parseTiming(timing string) (float64, error) {
	semicolonSplit := strings.Split(timing, ":")
	secs, err := strconv.ParseFloat(semicolonSplit[1], 64)
	if err != nil {
		return -1, errors.TimingReadFail
	}
	mins, err := strconv.Atoi(semicolonSplit[0])
	if err != nil {
		return -1, errors.TimingReadFail
	}

	return secs + float64(mins*60), nil
}
