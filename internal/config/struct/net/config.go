package net

type Config struct {
	// Protocol represents the protocol used to connect or to start a server
	// on. Can use values available in net.Listen (so "unix", "tcp" and some other variations)
	// and empty for standalone mode.
	Protocol string `toml:"protocol"`
	// ListenAt represents the path of a server to listen to.
	// If lrcsnc fails to connect to a server at this path, then it crashes.
	ListenAt string `toml:"listen-at"`
}
