package cgroups

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	cgroups "github.com/containerd/cgroups/v3/cgroup2"
	"github.com/containerd/cgroups/v3/cgroup2/stats"
)

// [cgroups.Manager]
type Manager struct{ path string }

// [cgroups.Load]
func Load(group string) (*Manager, error) {
	return &Manager{filepath.Join("/sys/fs/cgroup", group)}, nil
}

// [cgroups.Manager.Controllers]
func (m *Manager) Controllers() ([]string, error) {
	b, err := os.ReadFile(filepath.Join(m.path, "cgroup.controllers"))
	if err != nil {
		panic(err)
	}
	return strings.Fields(string(b)), nil
}

// [cgroups.Manager.ToggleControllers]
func (c *Manager) ToggleControllers(controllers []string) error {
	return os.WriteFile(filepath.Join(c.path, "cgroup.subtree_control"), []byte(strings.Join(controllers, " ")), 0)
}

// [cgroups.Manager.Stat]
func (m *Manager) Stat() (*stats.Metrics, error) {
	b, err := os.ReadFile(filepath.Join(m.path, "pids.max"))
	if err != nil {
		panic(err)
	}
	limit, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		panic(err)
	}
	b, err = os.ReadFile(filepath.Join(m.path, "pids.current"))
	if err != nil {
		panic(err)
	}
	current, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		panic(err)
	}
	return &stats.Metrics{Pids: &stats.PidsStat{Limit: limit, Current: current}}, nil
}

// [cgroups.Manager.Update]
func (m *Manager) Update(resources *cgroups.Resources) error {
	if pids := resources.Pids; pids != nil {
		if pids.Max != 0 {
			return os.WriteFile(filepath.Join(m.path, "pids.max"), []byte(strconv.FormatInt(pids.Max, 10)), 0)
		}
	}
	return nil
}

// [cgroups.Manager.Procs]
func (m *Manager) Procs() ([]uint64, error) {
	b, err := os.ReadFile(filepath.Join(m.path, "cgroup.procs"))
	if err != nil {
		panic(err)
	}
	pids := []uint64{}
	for f := range strings.FieldsSeq(string(b)) {
		pid, err := strconv.ParseUint(f, 10, 0)
		if err != nil {
			panic(err)
		}
		pids = append(pids, pid)
	}
	return pids, nil
}

// [cgroups.Manager.AddProc]
func (m *Manager) AddProc(pid uint64) error {
	return os.WriteFile(filepath.Join(m.path, "cgroup.procs"), []byte(strconv.FormatUint(pid, 10)), 0)
}

// [cgroups.Manager.Freeze]
func (m *Manager) Freeze() error {
	return os.WriteFile(filepath.Join(m.path, "cgroup.freeze"), []byte("1"), 0)
}

// [cgroups.Manager.Thaw]
func (m *Manager) Thaw() error {
	return os.WriteFile(filepath.Join(m.path, "cgroup.freeze"), []byte("0"), 0)
}

// [cgroups.Manager.Kill]
func (m *Manager) Kill() error {
	return os.WriteFile(filepath.Join(m.path, "cgroup.kill"), []byte("1"), 0)
}

// [cgroups.Manager.Delete]
func (m *Manager) Delete() error { return os.RemoveAll(m.path) }
