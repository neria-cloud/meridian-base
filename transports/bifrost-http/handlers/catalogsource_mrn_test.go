package handlers

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/neria-cloud/meridian-base/framework/modelcatalog/datasheet"
)

func TestCatalogSourceGates(t *testing.T) {
	cases := []struct {
		name     string
		resolver datasheet.SourceResolver
		spec     string
		feed     string
	}{
		{"no resolver", nil, "https://spec.example/openapi.json", "https://feed.example/rss"},
		{"redirect", func(kind datasheet.SourceKind, _ string) string { return "https://mirror.example/" + string(kind) }, "https://mirror.example/openapi_spec", "https://mirror.example/rss_feed"},
		{"file spec", func(kind datasheet.SourceKind, _ string) string { return "file:///srv/" + string(kind) }, "/srv/openapi_spec", "file:///srv/rss_feed"},
		{"skip", func(datasheet.SourceKind, string) string { return "" }, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			datasheet.SetSourceResolver(c.resolver)
			t.Cleanup(func() { datasheet.SetSourceResolver(nil) })
			if got := resolveOpenAPISpecSource("https://spec.example/openapi.json"); got != c.spec {
				t.Errorf("spec source = %q, want %q", got, c.spec)
			}
			if got := resolveRSSFeedURL("https://feed.example/rss"); got != c.feed {
				t.Errorf("feed URL = %q, want %q", got, c.feed)
			}
			if c.spec != "" {
				return
			}
			if _, err := loadBifrostMCPServer(context.Background(), BifrostMCPOptions{BaseURL: "http://127.0.0.1:1"}); !errors.Is(err, ErrBifrostMCPSpecSkipped) {
				t.Errorf("load with a skipped spec: %v", err)
			}
			if msg := (&RSSFeedsHandler{}).probeFeed("https://feed.example/rss"); msg != rssFeedSkippedMessage {
				t.Errorf("probe of a skipped feed = %q", msg)
			}
		})
	}
}

func TestCatalogSourceFileSpecLoads(t *testing.T) {
	spec, err := filepath.Abs(filepath.Join("..", "..", "openapi", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	datasheet.SetSourceResolver(func(kind datasheet.SourceKind, configured string) string {
		if kind == datasheet.SourceOpenAPISpec {
			return "file://" + spec
		}
		return configured
	})
	t.Cleanup(func() { datasheet.SetSourceResolver(nil) })
	if _, err := loadBifrostMCPServer(context.Background(), bifrostMCPTestOptions(false)); err != nil {
		t.Fatalf("a file:// redirect to the shipped spec does not load: %v", err)
	}
}
