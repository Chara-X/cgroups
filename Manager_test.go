package cgroups_test

import (
	"fmt"

	"github.com/Chara-X/cgroups"
)

func ExampleManager_Controllers() {
	m, err := cgroups.Load("system.slice")
	if err != nil {
		panic(err)
	}
	cs, err := m.Controllers()
	if err != nil {
		panic(err)
	}
	fmt.Println(cs)
	// Output:
	// [cpu memory pids]
}
func ExampleManager_Procs() {
	m, err := cgroups.Load("system.slice/systemd-journald.service")
	if err != nil {
		panic(err)
	}
	procs, err := m.Procs()
	if err != nil {
		panic(err)
	}
	fmt.Println(procs)
	// Output:
	// [119]
}
func ExampleManager_Stat() {
	m, err := cgroups.Load("system.slice/systemd-journald.service")
	if err != nil {
		panic(err)
	}
	stat, err := m.Stat()
	if err != nil {
		panic(err)
	}
	fmt.Println(stat.Pids.Limit)
	fmt.Println(stat.Pids.Current)
	// Output:
	// 14406
	// 1
}
