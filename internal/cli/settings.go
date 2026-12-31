package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/spf13/pflag"

	koanfconfig "go.ralva.dev/lib/config/koanf"
)

// settings is the resolved m2p configuration. Each mapstructure tag is the
// TOML key, the lowercase part of the M2P_ environment variable and the flag
// name, so the three sources share one vocabulary.
type settings struct {
	Format    string `mapstructure:"format"`
	Paper     string `mapstructure:"paper"`
	Engine    string `mapstructure:"engine"`
	PageBreak string `mapstructure:"page-break"`
	NoFooter  bool   `mapstructure:"no-footer"`
	Open      bool   `mapstructure:"open"`
	Quiet     bool   `mapstructure:"quiet"`
}

// configFileService is the koanf service name: the config file is
// <service>.toml and its path override is CONFIG_FILE_<service>.
const configFileService = ConfigFileName

var (
	settingsOnce sync.Once
	appCfg       *settings
	appCfgFile   string
	appCfgErr    error
)

// configFlagSets holds the flag sets carrying config keys; each command
// registers its own in init, so the loader never names a command variable from
// a package-level initializer (that would be an initialization cycle).
var configFlagSets []*pflag.FlagSet

func registerConfigFlags(fs *pflag.FlagSet) {
	configFlagSets = append(configFlagSets, fs)
}

// loadSettings resolves the configuration once per process and reports the
// config file used ("" when none was loaded). A load failure — unreadable
// file, malformed TOML, unknown key — is reported to every caller: it fails
// the command instead of silently falling back to defaults.
func loadSettings() (*settings, string, error) {
	settingsOnce.Do(func() {
		appCfg, appCfgFile, appCfgErr = resolveSettings(configFlagPath(), changedConfigFlags())
	})
	return appCfg, appCfgFile, appCfgErr
}

// resolveSettings loads the configuration from the file at cfgFile ("" to
// search), the M2P_ environment variables and the given flags, in increasing
// precedence, then decodes them into settings.
func resolveSettings(cfgFile string, flags *pflag.FlagSet) (*settings, string, error) {
	path, err := resolveConfigPath(cfgFile)
	if err != nil {
		return nil, "", err
	}

	// The library takes the file path from CONFIG_FILE_<service>; set it for
	// the duration of the load so the file it reads is exactly the one
	// reported here, then restore the environment.
	envKey := koanfconfig.EnvConfigFilePrefix + configFileService
	prev, hadPrev := os.LookupEnv(envKey)
	if path != "" {
		if setErr := os.Setenv(envKey, path); setErr != nil {
			return nil, "", fmt.Errorf("set config path override: %w", setErr)
		}
	}
	defer restoreEnv(envKey, prev, hadPrev)

	cfg, err := koanfconfig.Load(koanfconfig.Options[settings]{
		Service:  configFileService,
		Dirs:     configSearchDirs(),
		Defaults: defaultSettings(),
		Env:      envSettings(),
		Flags:    flags,
	})
	if err != nil {
		return nil, "", err
	}
	return cfg, path, nil
}

// resolveConfigPath returns the config file to load: cfgFile when set (the
// --config flag, kept verbatim), else CONFIG_FILE_<service> when set, else the
// first config.toml found in the search dirs (returned absolute). "" means no
// config file.
func resolveConfigPath(cfgFile string) (string, error) {
	if cfgFile != "" {
		return cfgFile, nil
	}
	if p := os.Getenv(koanfconfig.EnvConfigFilePrefix + configFileService); p != "" {
		return p, nil
	}
	for _, dir := range configSearchDirs() {
		candidate := filepath.Join(dir, ConfigFileName+"."+ConfigFileType)
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			return filepath.Abs(candidate)
		}
	}
	return "", nil
}

// configSearchDirs returns the directories searched for config.toml: the
// working directory, then the XDG (or APPDATA on Windows) config dir.
func configSearchDirs() []string {
	dirs := []string{"."}
	if d := xdgConfigDir(); d != "" {
		dirs = append(dirs, d)
	}
	return dirs
}

// configFlagPath returns the --config flag value ("" when not set).
func configFlagPath() string {
	path, _ := rootCmd.PersistentFlags().GetString("config")
	return path
}

func defaultSettings() map[string]any {
	return map[string]any{
		KeyFormat:    DefaultFormat,
		KeyPaper:     DefaultPaper,
		KeyEngine:    DefaultEngine,
		KeyNoFooter:  false,
		KeyOpen:      false,
		KeyPageBreak: DefaultPageBreak,
		KeyQuiet:     false,
	}
}

// envSettings maps each config key to its environment variable, keeping the
// exact names the previous loader answered to: M2P_ prefix, key uppercased
// as-is, hyphens included.
func envSettings() map[string]string {
	return map[string]string{
		KeyFormat:    EnvPrefix + "_FORMAT",
		KeyPaper:     EnvPrefix + "_PAPER",
		KeyEngine:    EnvPrefix + "_ENGINE",
		KeyNoFooter:  EnvPrefix + "_NO-FOOTER",
		KeyOpen:      EnvPrefix + "_OPEN",
		KeyPageBreak: EnvPrefix + "_PAGE-BREAK",
		KeyQuiet:     EnvPrefix + "_QUIET",
	}
}

// changedConfigFlags returns a flag set holding only the config flags the
// user actually set, so an untouched flag default can never shadow the config
// file or the environment (BindPFlag semantics, which posflag reproduces
// through pflag's Changed marks).
func changedConfigFlags() *pflag.FlagSet {
	bound := pflag.NewFlagSet("m2p-config", pflag.ContinueOnError)
	seen := make(map[string]struct{})
	for _, fs := range configFlagSets {
		fs.VisitAll(func(f *pflag.Flag) {
			if !f.Changed || !isConfigKey(f.Name) {
				return
			}
			if _, dup := seen[f.Name]; dup {
				return
			}
			seen[f.Name] = struct{}{}
			switch f.Value.Type() {
			case "bool":
				value, _ := strconv.ParseBool(f.Value.String())
				bound.Bool(f.Name, value, "")
			case "string":
				bound.String(f.Name, f.Value.String(), "")
			default:
				return
			}
			bound.Lookup(f.Name).Changed = true
		})
	}
	return bound
}

// isConfigKey reports whether name is one of the config keys shared by the
// TOML file, the M2P_ environment variables and the flags.
func isConfigKey(name string) bool {
	switch name {
	case KeyFormat, KeyPaper, KeyEngine, KeyNoFooter, KeyOpen, KeyPageBreak, KeyQuiet:
		return true
	default:
		return false
	}
}

func restoreEnv(key, prev string, existed bool) {
	if !existed {
		_ = os.Unsetenv(key)
		return
	}
	_ = os.Setenv(key, prev)
}
