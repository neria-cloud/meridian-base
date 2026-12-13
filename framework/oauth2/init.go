package oauth2

import (
	meridian "github.com/neria-cloud/meridian-base/core"
	"github.com/neria-cloud/meridian-base/core/schemas"
)

// logger defaults to the standard logger so discovery that runs before
// NewOAuth2Provider (config.json load) can log.
var logger schemas.Logger = meridian.NewDefaultLogger(schemas.LogLevelInfo)

func SetLogger(l schemas.Logger) {
	logger = l
}
