package i18n

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/BurntSushi/toml"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"

	"github.com/go-keel/keel/middleware/locale"
	"github.com/go-keel/keel/middleware/metadata"
)

// TestBundleLoadsAllLocaleFiles runs the language-file loading that startup does: a broken file panics and fails
// here, not after deployment. It hard-codes no language or entry: for each file it takes the file's own first entry
// and asserts it resolves in that file's language, so a derived repo's partially translated file passes too.
func TestBundleLoadsAllLocaleFiles(t *testing.T) {
	b := goi18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	files := loadMessageFiles(b, localeFS)
	if len(files) == 0 {
		t.Fatal("no embedded language files; the test asserts nothing")
	}

	for _, f := range files {
		if len(f.Messages) == 0 {
			continue
		}
		loc := goi18n.NewLocalizer(b, f.Tag.String())
		if _, err := loc.Localize(&goi18n.LocalizeConfig{MessageID: f.Messages[0].ID}); err != nil {
			t.Errorf("%s: language file not loaded into the bundle: %v", f.Path, err)
		}
	}
}

// TestLoadMessageFiles_SkipsTranslateDrafts: when translation drafts translate.*.toml sit next to the real files,
// the runtime gets the real translation. Without the skip, the draft loads later and overwrites it, and this fails.
func TestLoadMessageFiles_SkipsTranslateDrafts(t *testing.T) {
	fsys := fstest.MapFS{
		"active.zh-CN.toml":    {Data: []byte(`Greeting = "你好"`)},
		"translate.zh-CN.toml": {Data: []byte("[Greeting]\nhash = \"sha1-x\"\nother = \"hello\"\n")},
	}
	b := goi18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	loadMessageFiles(b, fsys)

	got, err := goi18n.NewLocalizer(b, "zh-CN").Localize(&goi18n.LocalizeConfig{MessageID: "Greeting"})
	if err != nil || got != "你好" {
		t.Fatalf("expected 你好, got %q (err %v)", got, err)
	}
}

// TestPartialTranslationFallsBackToEnglish: a language registered with only part of the entries, loaded the way
// startup loads files, gets its own text where it has one and the English file's text elsewhere, through the locale
// middleware the servers run. Not the message ID, and not the default text in code: that text is what a request gets
// when no file has the entry at all.
func TestPartialTranslationFallsBackToEnglish(t *testing.T) {
	fsys := fstest.MapFS{
		"active.en.toml": {Data: []byte("Greeting = \"Hello\"\nFarewell = \"Goodbye\"\n")},
		"active.fr.toml": {Data: []byte("Greeting = \"Bonjour\"\n")},
	}
	b := goi18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	loadMessageFiles(b, fsys)

	for _, c := range []struct{ id, want string }{
		{"Greeting", "Bonjour"},
		{"Farewell", "Goodbye"},
	} {
		msg := &goi18n.Message{ID: c.id, Other: "text in code"}
		if got := localizeIn(t, b, "fr", msg); got != c.want {
			t.Errorf("%s in fr: got %q, want %q", c.id, got, c.want)
		}
	}
}

// localizeIn translates msg behind the locale middleware, for a request with this Accept-Language.
func localizeIn(t *testing.T, b *goi18n.Bundle, lang string, msg *goi18n.Message) string {
	t.Helper()
	ctx, err := metadata.Set(context.Background(), metadata.KeyAcceptLanguage, lang)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	_, _ = locale.Server(b)(func(ctx context.Context, _ any) (any, error) {
		got = locale.Localize(ctx, msg)
		return nil, nil
	})(ctx, nil)
	return got
}
