package plot

import (
	"io"

	"github.com/go-echarts/go-echarts/v2/charts"
	eopts "github.com/go-echarts/go-echarts/v2/opts"

	"github.com/t1sk3/go-utils/core/constraints"
)

// WriteScatter2D renders points as an interactive HTML scatter plot,
// built with Apache ECharts, and writes the HTML document to w. Open
// it in a browser to hover a point for its coordinates and label, drag the bottom
// slider (or scroll) to zoom, and pan around.
//
// Each point may carry an optional Label, drawn as a caption next to its
// marker; leave it empty to plot a bare point (it still shows its
// coordinates on hover). Use WithTitle, WithXLabel, and WithYLabel to
// caption the graph itself.
//
//	pts := []plot.Point2D[int]{
//	    {X: 1, Y: 1, Label: "A"},
//	    {X: 2, Y: 4},
//	    {X: 3, Y: 9, Label: "C"},
//	}
//	err := plot.WriteScatter2D(w, pts, plot.WithTitle("y = x^2"))
func WriteScatter2D[E constraints.Number](w io.Writer, points []Point2D[E], opts ...Option) error {
	cfg := newConfig(opts...)

	data := make([]eopts.ScatterData, len(points))
	for i, p := range points {
		data[i] = eopts.ScatterData{
			Name:  guard(p.Label),
			Value: []any{float64(p.X), float64(p.Y)},
		}
	}

	chart := charts.NewScatter()
	chart.SetGlobalOptions(
		charts.WithInitializationOpts(eopts.Initialization{
			Width:     cfg.width,
			Height:    cfg.height,
			Theme:     cfg.theme,
			PageTitle: pageTitle(cfg.title),
		}),
		charts.WithTitleOpts(eopts.Title{Title: guard(cfg.title)}),
		charts.WithXAxisOpts(eopts.XAxis{Type: "value", Name: guard(cfg.xLabel), Scale: eopts.Bool(true)}),
		charts.WithYAxisOpts(eopts.YAxis{Type: "value", Name: guard(cfg.yLabel), Scale: eopts.Bool(true)}),
		charts.WithTooltipOpts(eopts.Tooltip{Show: eopts.Bool(true), Trigger: "item"}),
		charts.WithDataZoomOpts(
			eopts.DataZoom{Type: "inside"},
			eopts.DataZoom{Type: "slider"},
		),
		charts.WithToolboxOpts(eopts.Toolbox{
			Show: eopts.Bool(true),
			Feature: &eopts.ToolBoxFeature{
				SaveAsImage: &eopts.ToolBoxFeatureSaveAsImage{Show: eopts.Bool(true)},
				DataZoom:    &eopts.ToolBoxFeatureDataZoom{Show: eopts.Bool(true)},
				Restore:     &eopts.ToolBoxFeatureRestore{Show: eopts.Bool(true)},
			},
		}),
	)

	seriesOpts := []charts.SeriesOpts{
		// The {b} token renders each point's Name (our Label); it's simply
		// blank for unlabeled points, so this is safe to leave on always.
		charts.WithLabelOpts(eopts.Label{Show: eopts.Bool(true), Formatter: "{b}", Position: "top"}),
		charts.WithSeriesOpts(func(s *charts.SingleSeries) { s.SymbolSize = cfg.pointSize }),
	}
	if cfg.color != "" {
		seriesOpts = append(seriesOpts, charts.WithItemStyleOpts(eopts.ItemStyle{Color: guard(cfg.color)}))
	}
	chart.AddSeries("points", data, seriesOpts...)

	return render(w, chart.Render)
}

// SaveScatter2D is WriteScatter2D into the file at path, which it creates or
// truncates. The file is left untouched if rendering fails.
func SaveScatter2D[E constraints.Number](path string, points []Point2D[E], opts ...Option) error {
	return saveFile(path, func(w io.Writer) error {
		return WriteScatter2D(w, points, opts...)
	})
}
