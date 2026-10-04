package providers

import "lrcsnc/internal/pkg/types"

type LocalProviderConfig struct {
	Sources         []types.LocalLyricsSource `toml:"sources"`
	CacheInternally bool                      `toml:"cache-internally"`
}
