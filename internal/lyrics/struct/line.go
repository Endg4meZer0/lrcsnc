package lyricStruct

import (
	"encoding/json"
	"fmt"
	"lrcsnc/internal/pkg/log"
	"strings"
)

type Line struct {
	Words []Word
	Tags  LineTags
}

func (l Line) Text() string {
	s := strings.Builder{}
	for _, word := range l.Words {
		_, err := s.WriteString(word.Text)
		if err != nil {
			log.Error("lyrics/struct/Line.Text", "Failed to write word's text to strings.Builder: "+err.Error())
			return "error string"
		}
	}

	return s.String()
}

type Lyrics []Line

func (lyrics Lyrics) CalculateMultiplierFor(ind int) (value int) {
	if ind == -1 {
		return 0
	}
	if lyrics[ind].Text() == "" {
		return 0
	}

	for i := ind - 1; i >= 0 && lyrics[ind].Text() == lyrics[i].Text() && lyrics[ind].Tags.IsWeakEqualTo(&lyrics[i].Tags); i-- {
		value++
	}
	return value + 1
}

func (lyrics Lyrics) ToJSON() string {
	d, err := json.Marshal(lyrics)
	if err != nil {
		log.Fatal("pkg/structs/player", fmt.Sprintf("Failed to marshal lyrics; what's wrong? Error: %v", err))
	}
	return string(d)
}
