package lrc

type LRCFormat int

const (
	LRCFormatPlain LRCFormat = iota
	LRCFormatSynced
	LRCFormatEnhanced // for future, TODO
)
