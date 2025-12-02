package parts

import (
	"github.com/kaaax0815/0nd/motd/pkg/os"
)

func NewKernelPart() string {
	needsRestart := os.NeedsNewKernel()
	if needsRestart {
		return "*** Newer Kernel available ***"
	}
	return ""
}
