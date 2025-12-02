package parts

import (
	"github.com/kaaax0815/0nd/motd/pkg/os"
)

func NewRestartPart() string {
	needsRestart := os.NeedsRestart()
	if needsRestart {
		return "*** System restart required ***"
	}
	return ""
}
