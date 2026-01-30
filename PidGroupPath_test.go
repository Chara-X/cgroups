package cgroups_test

import (
	"fmt"

	"github.com/Chara-X/cgroups"
)

func ExamplePidGroupPath() {
	path, err := cgroups.PidGroupPath(1)
	if err != nil {
		panic(err)
	}
	fmt.Println(path)
	// Output:
	// /init.scope
}
