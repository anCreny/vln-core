package transient

import (
	controlsclient "github.com/anCreny/vln-core/internal/cli/controls-client"
)

type Scope struct {
	Client  *controlsclient.Controls
	WorkDir string
}
