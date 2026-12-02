package romanization_test

import (
	"lrcsnc/internal/lyrics/romanization"
	lyricStruct "lrcsnc/internal/lyrics/struct"
	"lrcsnc/internal/pkg/global"
	"testing"
)

func TestRomanize(t *testing.T) {
	global.Config.C.Lyrics.Romanization.Chinese = true
	global.Config.C.Lyrics.Romanization.Korean = true

	krLyrics := []lyricStruct.Line{{Text: "어? 나한테 다가오니?"}}
	zhLyrics := []lyricStruct.Line{{Text: "哦？你在接近我吗？"}}
	romanLyrics := []lyricStruct.Line{{Text: "france?!?"}}

	romanization.Romanize(krLyrics)
	romanization.Romanize(zhLyrics)
	romanization.Romanize(romanLyrics)

	rightAnswerKorean := []lyricStruct.Line{{Text: "Eo? Nahante dagaoni?"}}
	rightAnswerChinese := []lyricStruct.Line{{Text: "Ó? Nǐzàijiējìnwǒma?"}}
	rightAnswerDefault := []lyricStruct.Line{{Text: "france?!?"}}

	if krLyrics[0] != rightAnswerKorean[0] ||
		zhLyrics[0] != rightAnswerChinese[0] ||
		romanLyrics[0] != rightAnswerDefault[0] {
		t.Errorf(
			"[tests/romanization/TestRomanize] ERROR: Expected \"%v\", \"%v\" and \"%v\"; received \"%v\", \"%v\" and \"%v\"",
			rightAnswerKorean[0], rightAnswerChinese[0], rightAnswerDefault[0],
			krLyrics[0], zhLyrics[0], romanLyrics[0])
	}
}
