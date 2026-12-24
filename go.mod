module github.com/t1sk3/eulerlib/v4

go 1.27.0

// v4.0.1 was tagged on the same files as v4.1.0, so it is a feature
// release with a patch number. Use v4.1.0 or later.
retract v4.0.1

require (
	github.com/schollz/progressbar/v3 v3.19.1
	github.com/t1sk3/eulerlib/workbench v1.0.0
	github.com/t1sk3/go-utils v0.6.1
)

require (
	github.com/go-echarts/go-echarts/v2 v2.7.3 // indirect
	github.com/mitchellh/colorstring v0.0.0-20190213212951-d06e56a500db // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/term v0.48.0 // indirect
)

// TEMPORARY, remove before merging: workbench v1.0.0 is not tagged yet.
replace github.com/t1sk3/eulerlib/workbench => ./workbench
