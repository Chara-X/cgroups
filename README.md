# cgroups

## Examples

## Simplifications

- Remove `Resources` type: `Value` type is private
- Remove `New*` methods: use systemd to create cgroups
- Remove:

```go
// [cgroups.LoadSystemd]
func LoadSystemd(group string) (*Manager, error) {
	path := ""
	if strings.HasSuffix(group, ".slice") && strings.Contains(group, "-") {
		parts := strings.Split(group, "-")
		for i := range parts {
			s := strings.Join(parts[0:i+1], "-")
			if !strings.HasSuffix(s, ".slice") {
				s += ".slice"
			}
			path = filepath.Join(path, s)
		}
	} else {
		path = filepath.Join(path, group)
	}
	return &Manager{filepath.Join("/sys/fs/cgroup", path)}, nil
}
```

```go
// [cgroups.Manager.DeleteSystemd]
func (c *Manager) DeleteSystemd() error {
	ctx := context.TODO()
	conn, err := systemdDbus.NewWithContext(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	group := systemdUnitFromPath(c.path)
	ch := make(chan string)
	_, err = conn.StopUnitContext(ctx, group, "replace", ch)
	if err != nil {
		return err
	}
	<-ch
	return nil
}
```
