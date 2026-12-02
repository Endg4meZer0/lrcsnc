package config

import (
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	configStruct "lrcsnc/internal/config/struct"
	"lrcsnc/internal/pkg/global"
	"lrcsnc/internal/pkg/types"
)

type ValidationError struct {
	Path    string
	Message string
	Fatal   bool
}

func (v ValidationError) Error() string {
	return v.Message
}

type ValidationErrors []ValidationError

func Validate(c *configStruct.Config) (errs ValidationErrors) {
	errs = make(ValidationErrors, 0)

	// Check whether protocol value is allowed
	if c.Net.Protocol != "" && c.Net.Protocol != "unix" && c.Net.Protocol != "tcp" && c.Net.Protocol != "tcp4" && c.Net.Protocol != "tcp6" {
		errs = append(errs, ValidationError{
			Path:    "net/protocol",
			Message: fmt.Sprintf("'%s' is not a valid value. Expected \"\", \"unix\", \"tcp\", \"tcp4\" or \"tcp6\"", c.Net.Protocol),
			Fatal:   true,
		})
	}

	// Check whether listen path value is allowed
	if strings.HasPrefix(c.Net.Protocol, "tcp") && len(strings.Split(c.Net.ListenAt, ":")) != 2 {
		errs = append(errs, ValidationError{
			Path:    "net/listen-path",
			Message: fmt.Sprintf("'%s' is not a valid value. Paired with \"tcp\" protocol, it should consist of <host>:<port>", c.Net.ListenAt),
			Fatal:   true,
		})
	}

	// Check whether lyrics providers values are valid (only if server)
	if global.IsServer {
		for _, provider := range c.Lyrics.Providers {
			if provider != types.LyricsProviderLrclib && provider != types.LyricsProviderLocal {
				errs = append(errs, ValidationError{
					Path:    "lyrics/providers",
					Message: fmt.Sprintf("'%s' is not a valid value. Allowed values are 'local' and 'lrclib'", provider),
					Fatal:   true,
				})
			}
		}
	}

	// Check whether local provider's sources are valid (only if server)
	if global.IsServer {
		for _, source := range c.Lyrics.LocalProviderConfig.Sources {
			if !types.IsValidLocalLyricsSource(source) {
				errs = append(errs, ValidationError{
					Path:    "lyrics/providers-local/sources",
					Message: fmt.Sprintf("'%s' is not a valid value. Allowed values are 'embedded', 'lrc' and 'ttml'. If the local provider is enabled, this error is fatal", source),
					Fatal:   slices.Contains(c.Lyrics.Providers, types.LyricsProviderLocal),
				})
			}
		}
	}

	// Check if client's output's destination is writeable if it's not stdout
	if !global.IsServer && c.Client.Destination != "stdout" && !isPathWriteable(c.Client.Destination) {
		errs = append(errs, ValidationError{
			Path:    "client-output/destination",
			Message: fmt.Sprintf("'%s' is not a writeable path. Please make sure the path exists and is writeable", c.Client.Destination),
			Fatal:   true,
		})
	}

	// Check if the instrumental interval is set to <0.1s
	if !global.IsServer && c.Client.ExtraFormat.Instrumental.Interval < 0.1 {
		errs = append(errs, ValidationError{
			Path:    "client-output/format/instrumental/interval",
			Message: fmt.Sprintf("'%f' is not a valid value. Using the possible minimum instead (0.1s)", c.Client.ExtraFormat.Instrumental.Interval),
			Fatal:   false,
		})
		c.Client.ExtraFormat.Instrumental.Interval = 0.1
	}

	// Check if max symbols is less than 1
	if !global.IsServer && c.Client.ExtraFormat.Instrumental.MaxSymbols < 1 {
		errs = append(errs, ValidationError{
			Path:    "client-output/format/instrumental/max-symbols",
			Message: fmt.Sprintf("'%d' is not a valid value. Using the possible minimum instead (1)", c.Client.ExtraFormat.Instrumental.MaxSymbols),
			Fatal:   false,
		})
		c.Client.ExtraFormat.Instrumental.MaxSymbols = 1
	}

	// Check if the cache directory is fully accessable (only if server)
	if global.IsServer {
		if _, err := os.ReadDir(os.ExpandEnv(c.Cache.Dir)); os.IsNotExist(err) {
			err = os.MkdirAll(os.ExpandEnv(c.Cache.Dir), 0o755)
			if err != nil {
				errs = append(errs, ValidationError{
					Path:    "cache/dir",
					Message: "Can't access the provided cache directory (permissions issue or invalid path)",
					Fatal:   true,
				})
			}
		}
	}

	return
}

func isPathWriteable(p string) bool {
	p = path.Clean(p)
	f, err := os.OpenFile(p, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return false
	} else {
		f.Close()
		return true
	}
}
