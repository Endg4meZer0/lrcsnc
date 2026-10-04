package lyricStruct

import "maps"

type LineTags struct {
	// Key is an ID for the line in the lyrics
	Key uint
	// IsBg regulates if the line is sung in background or not.
	// It mostly should only regulate the size of the line in the output.
	IsBg bool
	// Agent specifies the performer of the line by their ID
	Agent uint
	// Translations is a map of translations
	// in a "lang->text" format
	Translations map[string]string
	// Romanizations is a map of romanizations
	// in a "lang->text" format
	Romanizations map[string]string
	// Other is a wild-card map of any other metadata
	// fields not encoded directly.
	Other map[string]any
}

// IsEqualTo returns if the tags are equal
// to each other in all the fields
func (first *LineTags) IsEqualTo(second *LineTags) bool {
	return first.Key == second.Key &&
		first.IsBg == second.IsBg &&
		first.Agent == second.Agent &&
		maps.Equal(first.Translations, second.Translations) &&
		maps.Equal(first.Romanizations, second.Romanizations) &&
		maps.Equal(first.Other, second.Other)
}

// IsWeakEqualTo returns if the tags are equal
// in Key, IsBg and Agent fields
func (first *LineTags) IsWeakEqualTo(second *LineTags) bool {
	return first.Key == second.Key &&
		first.IsBg == second.IsBg &&
		first.Agent == second.Agent
}
