package converter

import (
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
)

func TestEnsureHighlightStyleRegistersTheme(t *testing.T) {
	r, g, b := tokenRGB(chroma.Keyword)
	style := styles.Get(highlightTheme)
	if style == nil {
		t.Fatalf("style %q not registered after tokenRGB", highlightTheme)
	}
	// Keyword uses tokyoNightPurple (#bb9af7).
	if r != 0xbb || g != 0x9a || b != 0xf7 {
		t.Errorf("keyword RGB = (#%02x%02x%02x), want #bb9af7", r, g, b)
	}
}
