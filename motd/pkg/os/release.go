package os

import "github.com/acobaugh/osrelease"

func PrettyName() string {
	osrelease, err := osrelease.Read()
	if err != nil {
		return "NaN"
	}
	name := osrelease["PRETTY_NAME"]
	return name
}
