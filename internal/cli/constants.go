package cli

// Config keys: shared by the TOML file, the M2P_ environment variables (as
// their lowercase suffix) and the flag names.
const (
	KeyFormat    = "format"
	KeyPaper     = "paper"
	KeyEngine    = "engine"
	KeyNoFooter  = "no-footer"
	KeyOpen      = "open"
	KeyPageBreak = "page-break"
	KeyQuiet     = "quiet"
)

// Flag names not shared with the TOML config file.
const (
	flagConfig = "config"
	flagOutput = "output"
)

// EnvPrefix is the environment variable prefix
const EnvPrefix = "M2P"

// Default flag values
const (
	DefaultFormat    = "pdf"
	DefaultPaper     = "a4"
	DefaultEngine    = "auto"
	DefaultPageBreak = "none"
)

// Config file defaults
const (
	ConfigFileName = "config"
	ConfigFileType = "toml"
)

// ConfigFileHelp is the default config file path as shown in help text.
const ConfigFileHelp = "~/.config/m2p/config.toml"

// ConfigDirName is the config directory name
const ConfigDirName = "m2p"

// Environment variables
const (
	EnvAPPDATA       = "APPDATA"
	EnvXDGConfigHome = "XDG_CONFIG_HOME"
)

// ConfigPathDefault is the default config file path
const ConfigPathDefault = ".config"

// OS identifiers
const (
	OSWindows = "windows"
	OSDarwin  = "darwin"
)

// File open commands
const (
	OpenCmdWindows = "rundll32"
	OpenArgWindows = "url.dll,FileProtocolHandler"
	OpenCmdDarwin  = "open"
	OpenCmdLinux   = "xdg-open"
)
