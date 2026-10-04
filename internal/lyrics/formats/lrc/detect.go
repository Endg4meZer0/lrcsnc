package lrc

func DetectLrcFormat(data string) LRCFormat {
	if timingRegexp.MatchString(data) {
		return LRCFormatSynced
	} else {
		return LRCFormatPlain
	}
}
