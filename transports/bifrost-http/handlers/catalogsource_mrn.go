package handlers

import (
	"errors"
	"strings"

	"github.com/neria-cloud/meridian-base/framework/modelcatalog/datasheet"
)

// ErrBifrostMCPSpecSkipped reports that the catalog source policy skips the spec of /v1/mcp.
var ErrBifrostMCPSpecSkipped = errors.New("bifrost mcp: spec source skipped by the catalog source policy")

// rssFeedSkippedMessage answers a feed probe the catalog source policy skips.
const rssFeedSkippedMessage = "feed fetching is disabled by the catalog source policy"

// resolveOpenAPISpecSource returns the spec source to load for /v1/mcp; "" skips it.
// The loader takes an http(s) URL or a file path, so a file:// redirect becomes its path.
func resolveOpenAPISpecSource(source string) string {
	resolved := datasheet.ResolveSource(datasheet.SourceOpenAPISpec, source)
	if path, ok := strings.CutPrefix(resolved, "file://"); ok {
		return path
	}
	return resolved
}

// resolveRSSFeedURL returns the feed URL to fetch and to key the feed cache by; "" skips the feed.
//
// TODO(not planned): a redirect MUST be an http(s) URL that passes the external-URL check of rssfeed.Manager; file:// and private-network mirrors are rejected there.
func resolveRSSFeedURL(url string) string {
	return datasheet.ResolveSource(datasheet.SourceRSSFeed, url)
}

// logBifrostMCPLoadFailure logs why /v1/mcp has no server; a policy skip is expected and logged at info.
func logBifrostMCPLoadFailure(err error) {
	if errors.Is(err, ErrBifrostMCPSpecSkipped) {
		logger.Info("[Meridian MCP] %v", err)
		return
	}
	logger.Warn("[Meridian MCP] %s: %v", bifrostMCPUnavailableMsg, err)
}
