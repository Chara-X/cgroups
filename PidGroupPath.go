package cgroups

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	cgroups "github.com/containerd/cgroups/v3/cgroup2"
)

var _ = cgroups.PidGroupPath

// [cgroups.PidGroupPath]
func PidGroupPath(pid int) (string, error) {
	f, err := os.Open(fmt.Sprintf("/proc/%d/cgroup", pid))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		if p, ok := strings.CutPrefix(s.Text(), "0::"); ok {
			return p, nil
		}
	}
	panic("cgroup path not found")
}
