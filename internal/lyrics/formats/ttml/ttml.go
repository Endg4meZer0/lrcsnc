package ttml

import (
	"errors"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/types"
	"maps"
	"strconv"
	"strings"

	gottml "github.com/Endg4meZer0/go-ttml"
)

type Format struct{}

func (Format) ConvertFrom(data string) (lyricStruct.LyricsData, error) {
	ttml, err := gottml.ParseString(data)
	if err != nil {
		return lyricStruct.New(), err
	}

	out := lyricStruct.New()

	switch ttml.TimingType {
	case gottml.TimingTypeLine:
		out.State = types.LyricsStateSyncedLine
	case gottml.TimingTypeWord:
		out.State = types.LyricsStateSyncedWord
	default:
		return lyricStruct.New(), errors.New("unknown timing type found in TTML")
	}

	for agentID, agentData := range ttml.Metadata.Agents {
		if len(agentData) != 3 {
			return lyricStruct.New(), errors.New("unknown agent specification (the value's slice length doesn't equal to 3)")
		}
		idStr, found := strings.CutPrefix(agentID, "v")
		if !found {
			return lyricStruct.New(), errors.New("unknown agent specification (no 'v' beside agent ID)")
		}
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return lyricStruct.New(), errors.New("failed to parse agent ID into a number")
		}
		out.Agents[uint(id)] = agentData[2]
	}

	for _, part := range ttml.Body.Parts {
		for _, line := range part.Lines {
			outLine := lyricStruct.Line{}
			outLine.Tags.IsBg = line.IsBackground
			if line.Translations != nil {
				maps.Copy(line.Translations, outLine.Tags.Translations)
			}
			if line.Romanizations != nil {
				maps.Copy(line.Romanizations, outLine.Tags.Romanizations)
			}

			keyID, err := strconv.Atoi(line.Key)
			if err != nil {
				return lyricStruct.New(), errors.New("failed to parse agent ID into a number")
			}
			outLine.Tags.Key = uint(keyID)

			idStr, found := strings.CutPrefix(line.Agent, "v")
			if !found {
				return lyricStruct.New(), errors.New("unknown agent specification (no 'v' beside agent ID)")
			}
			agentID, err := strconv.Atoi(idStr)
			if err != nil {
				return lyricStruct.New(), errors.New("failed to parse agent ID into a number")
			}
			outLine.Tags.Agent = uint(agentID)

			for _, word := range line.LineParts {
				outLine.Words = append(outLine.Words, lyricStruct.Word{
					Start:         float64(word.Begin) / 1000,
					End:           float64(word.End) / 1000,
					Text:          word.Value,
					HasSpaceAfter: word.HasSpaceAfter,
				})
			}
		}
	}

	return out, nil
}
