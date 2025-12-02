package parts

import (
	"fmt"
	"strings"

	"github.com/kaaax0815/0nd/motd/pkg/os"
)

func NewHeaderPart() string {
	uname := os.NewUname()
	baseVersion := uname.KernelRelease
	if !strings.HasSuffix(uname.KernelRelease, uname.Machine) {
		baseVersion += " " + uname.Machine
	}
	return fmt.Sprintf("Welcome to %s (%s %s)", os.PrettyName(), uname.Os, baseVersion)
}
