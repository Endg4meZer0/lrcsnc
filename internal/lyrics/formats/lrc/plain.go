package lrc

import (
	"lrcsnc/internal/lyrics/errors"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
	"regexp"
	"strings"
)

var tagRegexp = regexp.MustCompile(`^\[.+:.+\]$`)

func convertPlain(data string) (lyricStruct.LyricsData, error) {
	lines := strings.Split(data, "\n")
	hasNotAnEmptyLine := false

	out := lyricStruct.New()
	out.State = types.LyricsStatePlain
	out.Agents = map[uint]string{1: ""}
	keyCount := 1

	out.Lyrics = make(lyricStruct.Lyrics, 0, len(lines))
	for _, line := range lines {
		if tagRegexp.MatchString(strings.TrimSpace(line)) {
			continue
		}
		if strings.TrimSpace(line) != "" {
			hasNotAnEmptyLine = true
		}
		isBg := strings.HasPrefix(line, "(") && strings.HasSuffix(line, ")")
		out.Lyrics = append(out.Lyrics, lyricStruct.Line{
			Words: []lyricStruct.Word{
				{
					Start:         0,
					End:           0,
					Text:          strings.TrimSpace(line),
					HasSpaceAfter: false,
				},
			},
			Tags: lyricStruct.LineTags{
				Key:           uint(keyCount),
				IsBg:          isBg,
				Agent:         1,
				Translations:  nil,
				Romanizations: nil,
				Other:         nil,
			},
		})
		keyCount++
	}
	if !hasNotAnEmptyLine {
		return lyricStruct.New(), errors.EmptyLyricsError
	}
	return out, nil
}
