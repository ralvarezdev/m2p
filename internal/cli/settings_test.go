package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"

	koanfconfig "go.ralva.dev/lib/config/koanf"
)

// isolateConfig points the config search at empty temp dirs and neutralizes
// every M2P_ variable and the CONFIG_FILE_ path override, so a test sees only
// what it sets up.
func isolateConfig(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv(EnvXDGConfigHome, t.TempDir())
	t.Setenv(koanfconfig.EnvConfigFilePrefix+configFileService, "")
	for _, key := range []string{
		EnvPrefix + "_FORMAT",
		EnvPrefix + "_PAPER",
		EnvPrefix + "_ENGINE",
		EnvPrefix + "_NO-FOOTER",
		EnvPrefix + "_OPEN",
		EnvPrefix + "_PAGE-BREAK",
		EnvPrefix + "_QUIET",
	} {
		t.Setenv(key, "")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// setFlag returns a flag set with one flag marked changed, the way cobra does
// when the user passes it.
func setFlag(t *testing.T, name, value string) *pflag.FlagSet {
	t.Helper()
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String(name, DefaultPaper, "")
	if err := fs.Set(name, value); err != nil {
		t.Fatalf("set flag %s: %v", name, err)
	}
	return fs
}

func TestResolveSettingsDefaults(t *testing.T) {
	isolateConfig(t)

	cfg, file, err := resolveSettings("", nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if file != "" {
		t.Errorf("config file = %q, want none", file)
	}
	if cfg.Format != DefaultFormat || cfg.Paper != DefaultPaper || cfg.Engine != DefaultEngine {
		t.Errorf("defaults = %q/%q/%q, want %q/%q/%q",
			cfg.Format, cfg.Paper, cfg.Engine, DefaultFormat, DefaultPaper, DefaultEngine)
	}
	if cfg.PageBreak != DefaultPageBreak {
		t.Errorf("page-break = %q, want %q", cfg.PageBreak, DefaultPageBreak)
	}
	if cfg.NoFooter || cfg.Open || cfg.Quiet {
		t.Errorf("bool defaults = %v/%v/%v, want all false", cfg.NoFooter, cfg.Open, cfg.Quiet)
	}
}

func TestResolveSettingsFileInCwd(t *testing.T) {
	isolateConfig(t)
	writeFile(t, "config.toml", "paper = \"letter\"\nquiet = true\n")

	cfg, file, err := resolveSettings("", nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want, _ := filepath.Abs("config.toml")
	if file != want {
		t.Errorf("config file = %q, want %q", file, want)
	}
	if cfg.Paper != "letter" || !cfg.Quiet {
		t.Errorf("values = %q/%v, want letter/true", cfg.Paper, cfg.Quiet)
	}
	if got := os.Getenv(koanfconfig.EnvConfigFilePrefix + configFileService); got != "" {
		t.Errorf("CONFIG_FILE_ override leaked: %q", got)
	}
}

func TestResolveSettingsXdgDirAndPrecedence(t *testing.T) {
	isolateConfig(t)
	xdg := os.Getenv(EnvXDGConfigHome)
	writeFile(t, filepath.Join(xdg, ConfigDirName, "config.toml"), "paper = \"a3\"\n")
	writeFile(t, "config.toml", "paper = \"letter\"\n")

	cfg, file, err := resolveSettings("", nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want, _ := filepath.Abs("config.toml")
	if file != want {
		t.Errorf("config file = %q, want cwd to win: %q", file, want)
	}
	if cfg.Paper != "letter" {
		t.Errorf("paper = %q, want letter from cwd", cfg.Paper)
	}
}

func TestResolveSettingsEnvBeatsFile(t *testing.T) {
	isolateConfig(t)
	writeFile(t, "config.toml", "paper = \"letter\"\n")
	t.Setenv(EnvPrefix+"_PAPER", "a3")

	cfg, _, err := resolveSettings("", nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Paper != "a3" {
		t.Errorf("paper = %q, want a3 from env", cfg.Paper)
	}
}

func TestResolveSettingsFlagBeatsEnv(t *testing.T) {
	isolateConfig(t)
	t.Setenv(EnvPrefix+"_PAPER", "a3")

	cfg, _, err := resolveSettings("", setFlag(t, KeyPaper, "legal"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Paper != "legal" {
		t.Errorf("paper = %q, want legal from flag", cfg.Paper)
	}
}

func TestResolveSettingsUnchangedFlagDoesNotShadow(t *testing.T) {
	isolateConfig(t)
	writeFile(t, "config.toml", "paper = \"letter\"\n")
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String(KeyPaper, DefaultPaper, "") // defined, never set by the user

	cfg, _, err := resolveSettings("", fs)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Paper != "letter" {
		t.Errorf("paper = %q, want letter: an untouched flag default must not win", cfg.Paper)
	}
}

func TestResolveSettingsFullPrecedence(t *testing.T) {
	isolateConfig(t)
	writeFile(t, "config.toml", "paper = \"letter\"\n")
	t.Setenv(EnvPrefix+"_PAPER", "a3")

	cfg, _, err := resolveSettings("", setFlag(t, KeyPaper, "legal"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Paper != "legal" {
		t.Errorf("paper = %q, want legal: flag > env > file > default", cfg.Paper)
	}
}

func TestResolveSettingsExplicitPath(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "custom.toml"), "open = true\n")

	cfg, file, err := resolveSettings(filepath.Join(dir, "custom.toml"), nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if file != filepath.Join(dir, "custom.toml") {
		t.Errorf("config file = %q, want the explicit path verbatim", file)
	}
	if !cfg.Open {
		t.Error("open = false, want true from the explicit file")
	}
	if got := os.Getenv(koanfconfig.EnvConfigFilePrefix + configFileService); got != "" {
		t.Errorf("CONFIG_FILE_ override leaked: %q", got)
	}
}

func TestResolveSettingsMissingExplicitPathFails(t *testing.T) {
	isolateConfig(t)

	missing := filepath.Join(t.TempDir(), "missing.toml")
	if _, _, err := resolveSettings(missing, nil); err == nil {
		t.Fatal("missing --config path: want an error, got defaults")
	}
}

func TestResolveSettingsUnknownKeyFails(t *testing.T) {
	isolateConfig(t)
	writeFile(t, "config.toml", "nonsense = 1\n")

	if _, _, err := resolveSettings("", nil); err == nil {
		t.Fatal("unknown key: want an error, got silent fallback")
	}
}

func TestResolveSettingsBrokenTomlFails(t *testing.T) {
	isolateConfig(t)
	writeFile(t, "config.toml", "not toml [[\n")

	if _, _, err := resolveSettings("", nil); err == nil {
		t.Fatal("broken TOML: want an error, got silent fallback")
	}
}

func TestResolveSettingsHyphenEnvNames(t *testing.T) {
	isolateConfig(t)
	t.Setenv(EnvPrefix+"_PAGE-BREAK", "h3")
	t.Setenv(EnvPrefix+"_NO-FOOTER", "true")

	cfg, _, err := resolveSettings("", nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.PageBreak != "h3" || !cfg.NoFooter {
		t.Errorf("values = %q/%v, want h3/true", cfg.PageBreak, cfg.NoFooter)
	}
}
