package xcmd

import (
	"context"
	"testing"

	"github.com/sandwich-go/xconf"
)

func TestAddToInheritsBoundFlags(t *testing.T) {
	var settings struct {
		Port int
		Host string
	}
	parent := NewCommand("server").BindSet(&settings).BindFieldPathSet("port")
	child := NewCommand("run", WithXConfOption(xconf.WithEnviron())).AddTo(parent)
	child.SetExecuter(func(context.Context, *Command) error { return nil })

	if err := parent.Execute(context.Background(), "run", "--port=9000"); err != nil {
		t.Fatal(err)
	}
	if settings.Port != 9000 {
		t.Errorf("port = %d, want 9000", settings.Port)
	}
	if paths := child.BindFieldPath(); len(paths) != 1 || paths[0] != "port" {
		t.Errorf("unexpected bound fields: %v", paths)
	}
}

func TestAddToPreservesChildBinding(t *testing.T) {
	parent := NewCommand("server").BindSet(&struct{ Port int }{})
	local := &struct{ Host string }{}
	child := NewCommand("run").BindSet(local).AddTo(parent)
	if child.Bind() != local {
		t.Fatal("child binding replaced")
	}
}

func TestSubCommandFieldPathsAreIndependent(t *testing.T) {
	parent := NewCommand("server").BindSet(&struct{ Port, Timeout int }{}).BindFieldPathSet("port", "timeout")
	parent.SubCommand("run").BindFieldPathReomove("port")
	if got := parent.BindFieldPath(); len(got) != 2 || got[0] != "port" {
		t.Errorf("parent paths changed to %v", got)
	}
}
