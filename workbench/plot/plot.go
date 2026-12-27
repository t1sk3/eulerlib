// Package plot renders small sets of 2D and 3D data points as interactive,
// browser-based scatter plots. Charts are built with Apache ECharts (via
// go-echarts/go-echarts, and its echarts-gl extension for 3D) and written
// out as a single HTML page to any io.Writer — open it in a browser to hover points for a
// tooltip, scroll/drag to zoom and pan, and, for Scatter3D, drag to orbit
// the 3D view.
//
// The file holds the data and chart options, but loads the ECharts
// scripts from go-echarts' asset host (go-echarts.github.io), so viewing
// it needs network access.
//
// Titles, axis captions, colors and point labels are escaped before they
// are embedded in the page, so they are safe to take from untrusted data.
package plot

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/t1sk3/go-utils/core/constraints"
)

// Point2D is a single labeled data point to plot in two dimensions. Label
// is optional — leave it empty to plot a bare point (it still shows its
// coordinates in the hover tooltip).
type Point2D[E constraints.Number] struct {
	X, Y  E
	Label string
}

// Point3D is a single labeled data point to plot in three dimensions.
// Label is optional — leave it empty to plot a bare point (it still shows
// its coordinates in the hover tooltip).
type Point3D[E constraints.Number] struct {
	X, Y, Z E
	Label   string
}

// config holds the rendering options built up by Option funcs.
type config struct {
	title                  string
	xLabel, yLabel, zLabel string
	width, height          string
	pointSize              float32
	color                  string
	theme                  string
}

// Option configures a plot. Pass zero or more to the Scatter functions; any
// left unset fall back to sane defaults.
type Option func(*config)

// WithTitle sets the title drawn above the chart.
func WithTitle(title string) Option {
	return func(c *config) { c.title = title }
}

// WithXLabel sets the x-axis caption.
func WithXLabel(label string) Option {
	return func(c *config) { c.xLabel = label }
}

// WithYLabel sets the y-axis caption.
func WithYLabel(label string) Option {
	return func(c *config) { c.yLabel = label }
}

// WithZLabel sets the z-axis caption. It has no effect on 2D plots.
func WithZLabel(label string) Option {
	return func(c *config) { c.zLabel = label }
}

// WithSize sets the rendered chart's canvas size in pixels.
func WithSize(width, height int) Option {
	return func(c *config) {
		c.width = fmt.Sprintf("%dpx", width)
		c.height = fmt.Sprintf("%dpx", height)
	}
}

// WithPointSize sets the diameter, in pixels, of the marker drawn for each
// point.
func WithPointSize(size float32) Option {
	return func(c *config) { c.pointSize = size }
}

// WithColor sets the marker color for the whole series. Any valid CSS
// color (name or hex code) is accepted; leave unset to use ECharts'
// default palette color.
func WithColor(color string) Option {
	return func(c *config) { c.color = color }
}

// WithTheme selects one of ECharts' built-in themes, e.g. "dark",
// "vintage", "macarons", "infographic", "shine", "roma", or "westeros".
// Left unset, the default light theme is used.
func WithTheme(theme string) Option {
	return func(c *config) { c.theme = theme }
}

func newConfig(opts ...Option) config {
	cfg := config{
		width:     "900px",
		height:    "600px",
		pointSize: 10,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

// pageTitle returns the browser tab title: the chart title if set, or a
// generic fallback.
func pageTitle(title string) string {
	if title != "" {
		return title
	}
	return "eulerlib plot"
}

// go-echarts embeds the chart options in a <script> element as JSON without
// escaping HTML, so a string containing "</script>" would end the script
// and inject markup. guard swaps the characters that matter for Unicode
// noncharacters (which pass through JSON encoding untouched), and unguard
// turns those into JSON \u escapes in the rendered page, where they decode
// back to the original characters inside the string.
var (
	guarder   = strings.NewReplacer("<", "\uFDD0", ">", "\uFDD1", "&", "\uFDD2")
	unguarder = strings.NewReplacer("\uFDD0", `\u003c`, "\uFDD1", `\u003e`, "\uFDD2", `\u0026`)
)

// guard prepares s for embedding in the chart options; the rendered page
// must go through unguard.
func guard(s string) string { return guarder.Replace(s) }

// unguard finishes what guard started on a rendered page.
func unguard(html string) string { return unguarder.Replace(html) }

// render runs a go-echarts Render method, finishes the escaping that guard
// started, and writes the page to w.
func render(w io.Writer, chart func(io.Writer) error) error {
	var buf bytes.Buffer
	if err := chart(&buf); err != nil {
		return err
	}
	_, err := io.WriteString(w, unguard(buf.String()))
	return err
}

// saveFile writes the output of write to the file at path. The output is
// built in memory first, so an error from write leaves the file untouched.
func saveFile(path string, write func(io.Writer) error) error {
	var buf bytes.Buffer
	if err := write(&buf); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
