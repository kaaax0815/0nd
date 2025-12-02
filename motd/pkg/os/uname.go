package os

import (
	"golang.org/x/sys/unix"
)

func charsToString(ca []byte) string {
	s := make([]byte, len(ca))
	var lens int
	for ; lens < len(ca); lens++ {
		if ca[lens] == 0 {
			break
		}
		s[lens] = uint8(ca[lens])
	}
	return string(s[0:lens])
}

type Uname struct {
	Os            string
	KernelRelease string
	Machine       string
}

func NewUname() *Uname {
	var utsname unix.Utsname
	_ = unix.Uname(&utsname)

	os := os(utsname)
	kernelRelease := kernelRelease(utsname)
	machine := machine(utsname)

	u := Uname{
		Os:            os,
		KernelRelease: kernelRelease,
		Machine:       machine,
	}

	return &u
}

func os(uname unix.Utsname) string {
	// uname -o
	return charsToString(uname.Sysname[:])
}

func kernelRelease(uname unix.Utsname) string {
	// uname -r
	version := charsToString(uname.Release[:])

	return version
}

func machine(uname unix.Utsname) string {
	// uname -m
	machine := charsToString(uname.Machine[:])

	return machine
}
