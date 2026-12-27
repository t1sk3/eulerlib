package plot

import (
	"io"

	"github.com/go-echarts/go-echarts/v2/charts"
	eopts "github.com/go-echarts/go-echarts/v2/opts"

	"github.com/t1sk3/go-utils/core/constraints"
)

// WriteScatter3D renders points as an interactive HTML 3D scatter plot,
// built with Apache ECharts' GL extension, and writes the HTML document to w. Open
// it in a browser to drag to orbit the view, scroll to zoom, and hover a point
// for its coordinates and label.
//
// Each point may carry an optional Label, drawn as a caption next to its
// marker; leave it empty to plot a bare point (it still shows its
// coordinates on hover). Use WithTitle, WithXLabel, WithYLabel, and
// WithZLabel to caption the graph itself.
//
//	pts := []plot.Point3D[float64]{
//	    {X: 1, Y: 0, Z: 0, Label: "A"},
//	    {X: 0, Y: 1, Z: 0, Label: "B"},
//	    {X: 0, Y: 0, Z: 1, Label: "C"},
//	}
//	err := plot.WriteScatter3D(w, pts, plot.WithTitle("unit points"))
func WriteScatter3D[E constraints.Number](w io.Writer, points []Point3D[E], opts ...Option) error {
	cfg := newConfig(opts...)

	data := make([]eopts.Chart3DData, len(points))
	for i, p := range points {
		item := eopts.Chart3DData{
			Name:  guard(p.Label),
			Value: []any{float64(p.X), float64(p.Y), float64(p.Z)},
		}
		if p.Label != "" {
			item.Label = &eopts.Label{Show: eopts.Bool(true), Formatter: "{b}", Position: "top"}
		}
		data[i] = item
	}

	chart := charts.NewScatter3D()
	chart.SetGlobalOptions(
		charts.WithInitializationOpts(eopts.Initialization{
			Width:     cfg.width,
			Height:    cfg.height,
			Theme:     cfg.theme,
			PageTitle: pageTitle(cfg.title),
		}),
		charts.WithTitleOpts(eopts.Title{Title: guard(cfg.title)}),
		charts.WithXAxis3DOpts(eopts.XAxis3D{Type: "value", Name: guard(cfg.xLabel)}),
		charts.WithYAxis3DOpts(eopts.YAxis3D{Type: "value", Name: guard(cfg.yLabel)}),
		charts.WithZAxis3DOpts(eopts.ZAxis3D{Type: "value", Name: guard(cfg.zLabel)}),
		charts.WithGrid3DOpts(eopts.Grid3D{Show: eopts.Bool(true)}),
		charts.WithTooltipOpts(eopts.Tooltip{Show: eopts.Bool(true), Trigger: "item"}),
	)

	// Note: WithScatterChartOpts is deliberately not used here — it would
	// clobber the "cartesian3D" CoordSystem that AddSeries sets on this
	// series with its own zero-valued CoordSystem field. WithSeriesOpts
	// mutates SymbolSize directly and leaves everything else untouched.
	seriesOpts := []charts.SeriesOpts{
		charts.WithSeriesOpts(func(s *charts.SingleSeries) { s.SymbolSize = cfg.pointSize }),
	}
	if cfg.color != "" {
		seriesOpts = append(seriesOpts, charts.WithItemStyleOpts(eopts.ItemStyle{Color: guard(cfg.color)}))
	}
	chart.AddSeries("points", data, seriesOpts...)

	return render(w, chart.Render)
}

// SaveScatter3D is WriteScatter3D into the file at path, which it creates or
// truncates. The file is left untouched if rendering fails.
func SaveScatter3D[E constraints.Number](path string, points []Point3D[E], opts ...Option) error {
	return saveFile(path, func(w io.Writer) error {
		return WriteScatter3D(w, points, opts...)
	})
}
