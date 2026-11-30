package native

import (
	"bytes"
	"context"
	"testing"

	reasonr "github.com/tycheg/reasonr-compiler"
	"github.com/tycheg/reasonr-engine/server"
)

// call runs a registered native function the way the interpreter does.
func call(t *testing.T, a *reasonr.Arena, name string, args ...reasonr.Value) reasonr.Value {
	t.Helper()
	for _, n := range reasonr.LinkedNatives() {
		if n == name {
			v, err := reasonr.CallNative(name, a, args)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			return v
		}
	}
	t.Fatalf("%s is not linked", name)
	return reasonr.None
}

// TestReference: the functions give H3's reference values.
func TestReference(t *testing.T) {
	a := reasonr.NewArena()
	c := call(t, a, "H3.cell", reasonr.Float(37.775938728915946), reasonr.Float(-122.41795063018799), reasonr.Int(9))
	if got := a.Text(c); got != "8928308280fffff" {
		t.Fatalf("cell: %s", got)
	}
	if got := a.Text(call(t, a, "H3.parent", c, reasonr.Int(7))); got != "872830828ffffff" {
		t.Errorf("parent: %s", got)
	}
	if n := len(a.Elems(call(t, a, "H3.ring", c, reasonr.Int(1)))); n != 7 {
		t.Errorf("ring k=1: %d cells", n)
	}
	if n := len(a.Elems(call(t, a, "H3.children", c, reasonr.Int(10)))); n != 7 {
		t.Errorf("children: %d cells", n)
	}
	if r := call(t, a, "H3.resolution", c).Int(); r != 9 {
		t.Errorf("resolution: %d", r)
	}
	if lat := call(t, a, "H3.lat", c).Float(); lat < 37.77 || lat > 37.78 {
		t.Errorf("lat: %f", lat)
	}
	if !Valid("8928308280fffff") || Valid("8928308280ffff") || Valid("zz") || Valid("") {
		t.Error("Valid")
	}
	lats := a.List(reasonr.Float(37.77), reasonr.Float(37.78), reasonr.Float(37.78), reasonr.Float(37.77))
	lons := a.List(reasonr.Float(-122.42), reasonr.Float(-122.42), reasonr.Float(-122.41), reasonr.Float(-122.41))
	if n := len(a.Elems(call(t, a, "H3.cells", lats, lons, reasonr.Int(9)))); n < 5 || n > 20 {
		t.Errorf("cells of a polygon: %d", n)
	}
	if _, err := reasonr.CallNative("H3.ring", a, []reasonr.Value{c, reasonr.Int(MaxRing + 1)}); err == nil {
		t.Error("a ring over the limit")
	}
}

// TestModel: a project with the module runs its tests on reasonrd with
// the package linked.
func TestModel(t *testing.T) {
	var out, errs bytes.Buffer
	if code := server.Run(context.Background(), []string{"test", "../testdata/nearby"}, &out, &errs); code != 0 {
		t.Fatalf("reasonrd test: %d\n%s%s", code, out.String(), errs.String())
	}
}
