# reasonr-h3

A ReasonR module: the hexagonal grid of [Uber's H3](https://h3geo.org). A model searches records by the cells near a point:

```rr
aggregate Unit
  id uuid
  at H3.Cell?

  index byCell(at)

  query(admin) Near(lat float, lon float) list<Unit.Id>
    let here = H3.cell(lat: lat, lon: lon, res: 9)
    return [Unit]
      .where(at in H3.ring(origin: here, k: 2))
      .limit(100)
      .select(id)
```

The declarations are in `src/contexts/H3/h3.rr`:

| Function | Result |
|---|---|
| `cell(lat, lon, res)` | The cell of a point at a resolution, 0 to 15 |
| `ring(origin, k)` | The cells within k steps, at most k = 50 |
| `parent(child, res)` | The ancestor at a coarser resolution |
| `children(parent, res)` | The descendants at a finer resolution, at most 2401 |
| `cells(lats, lons, res)` | The cells whose centers lie in a polygon, at most 10000 |
| `lat(center)`, `lon(center)` | The cell's center |
| `resolution(of)` | The cell's resolution |
| `distance(from, to)` | The grid steps between two cells |

`H3.Cell` is the cell's index in hexadecimal, such as `8928308280fffff`. The API accepts only valid cells.

## Use

A project requires the module in `reasonr.yaml`:

```yaml
requires:
  github.com/tycheg/reasonr-h3: v0.1.0
```

The functions are Go code over [h3-go](https://github.com/uber/h3-go), which wraps the C library with cgo, so the engine binary links the package `github.com/tycheg/reasonr-h3/native`:

- in a distribution's manifest, the package is one of its `plugins`;
- or `reasonr-build --host reasonrd` builds it as a binary plugin.

`reasonrd` refuses to start a model whose native functions are not linked. The build needs cgo and a C compiler.

## Development

`make check` runs the package's tests against H3's reference values and the test project `testdata/nearby` on `reasonrd`.
