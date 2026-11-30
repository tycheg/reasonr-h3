// Package native is the Go side of the ReasonR module H3 (compiler plan
// 0030): the hexagonal grid of github.com/uber/h3-go, which wraps the C
// library with cgo. A cell is the type H3.Cell, its canonical string the
// H3 index in hexadecimal ("8928308280fffff").
//
// A binary links the module by importing the package: a distribution's
// manifest lists it among its plugins, or reasonr-build --host builds it
// as a plugin.
package native

import (
	"errors"
	"fmt"
	"math"

	reasonr "github.com/tycheg/reasonr-compiler"
	h3 "github.com/uber/h3-go/v4"
)

// Limits keep one call's result small: a model searches by the cells it gets.
const (
	MaxRing     = 50     // the largest k of H3.ring
	MaxChildren = 2401   // the most children H3.children gives (7⁴)
	MaxCells    = 10_000 // the most cells H3.cells gives
)

func init() {
	reasonr.RegisterNativeType("H3.Cell", Valid)
	reg("H3.cell", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		c, err := h3.LatLngToCell(h3.NewLatLng(x[0].Float(), x[1].Float()), int(x[2].Int()))
		if err != nil {
			return reasonr.None, err
		}
		return a.String(c.String()), nil
	})
	reg("H3.ring", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		c, err := cell(a, x[0])
		if err != nil {
			return reasonr.None, err
		}
		k := int(x[1].Int())
		if k < 0 || k > MaxRing {
			return reasonr.None, fmt.Errorf("h3: the k of H3.ring is 0 to %d", MaxRing)
		}
		cells, err := h3.GridDisk(c, k)
		if err != nil {
			return reasonr.None, err
		}
		return set(a, cells), nil
	})
	reg("H3.parent", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		c, err := cell(a, x[0])
		if err != nil {
			return reasonr.None, err
		}
		p, err := c.Parent(int(x[1].Int()))
		if err != nil {
			return reasonr.None, err
		}
		return a.String(p.String()), nil
	})
	reg("H3.children", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		c, err := cell(a, x[0])
		if err != nil {
			return reasonr.None, err
		}
		res := int(x[1].Int())
		if n, err := c.ChildrenSize(res); err != nil || n > MaxChildren {
			return reasonr.None, fmt.Errorf("h3: H3.children gives at most %d cells", MaxChildren)
		}
		cells, err := c.Children(res)
		if err != nil {
			return reasonr.None, err
		}
		return set(a, cells), nil
	})
	reg("H3.cells", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		lats, lons := a.Elems(x[0]), a.Elems(x[1])
		if len(lats) != len(lons) || len(lats) < 3 {
			return reasonr.None, errors.New("h3: H3.cells takes a polygon of at least 3 points, as lats and lons of one length")
		}
		var loop h3.GeoLoop
		for i := range lats {
			loop = append(loop, h3.NewLatLng(lats[i].Float(), lons[i].Float()))
		}
		cells, err := h3.PolygonToCellsExperimental(h3.GeoPolygon{GeoLoop: loop}, int(x[2].Int()), h3.ContainmentCenter, MaxCells)
		if err != nil {
			return reasonr.None, fmt.Errorf("h3: H3.cells gives at most %d cells: %w", MaxCells, err)
		}
		return set(a, cells), nil
	})
	reg("H3.lat", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		ll, err := center(a, x[0])
		return reasonr.Float(ll.Lat), err
	})
	reg("H3.lon", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		ll, err := center(a, x[0])
		return reasonr.Float(ll.Lng), err
	})
	reg("H3.resolution", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		c, err := cell(a, x[0])
		if err != nil {
			return reasonr.None, err
		}
		return reasonr.Int(int64(c.Resolution())), nil
	})
	reg("H3.distance", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		c1, err := cell(a, x[0])
		if err != nil {
			return reasonr.None, err
		}
		c2, err := cell(a, x[1])
		if err != nil {
			return reasonr.None, err
		}
		d, err := c1.GridDistance(c2)
		if err != nil {
			return reasonr.None, err
		}
		return reasonr.Int(int64(d)), nil
	})
}

func reg(name string, fn reasonr.NativeFunc) { reasonr.RegisterNative(name, fn) }

// Valid reports whether s is the canonical string of an H3 cell.
func Valid(s string) bool {
	c := h3.Cell(h3.IndexFromString(s))
	return c.IsValid() && c.String() == s
}

func cell(a *reasonr.Arena, v reasonr.Value) (h3.Cell, error) {
	s := a.Text(v)
	if !Valid(s) {
		return 0, fmt.Errorf("h3: %q is not an H3 cell", s)
	}
	return h3.Cell(h3.IndexFromString(s)), nil
}

func center(a *reasonr.Arena, v reasonr.Value) (h3.LatLng, error) {
	c, err := cell(a, v)
	if err != nil {
		return h3.LatLng{Lat: math.NaN(), Lng: math.NaN()}, err
	}
	return c.LatLng()
}

func set(a *reasonr.Arena, cells []h3.Cell) reasonr.Value {
	m := a.Mark()
	for _, c := range cells {
		if c != 0 {
			a.Push(a.String(c.String()))
		}
	}
	return a.End(reasonr.KindSet, 0, m)
}
