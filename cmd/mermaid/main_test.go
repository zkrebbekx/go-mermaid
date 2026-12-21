package main

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

// runArgs runs the command with no stdin and discarded output.
func runArgs(args ...string) error {
	return run(args, strings.NewReader(""), io.Discard, io.Discard)
}

// writeTemp writes data to name in dir and returns the path.
func writeTemp(t *testing.T, dir, name, data string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	f, err := os.Create(filepath.Clean(path))
	if err != nil {
		t.Fatalf("creating %s: %v", path, err)
	}
	if _, err := f.WriteString(data); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("closing %s: %v", path, err)
	}
	return path
}

// readFile reads a file the test itself created.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(data)
}

func TestRunFileToFile(t *testing.T) {
	Convey("Given a diagram file and an output path", t, func() {
		dir := t.TempDir()
		in := writeTemp(t, dir, "d.mmd", "graph TD\nA --> B")
		out := filepath.Join(dir, "d.svg")

		Convey("When running with -o", func() {
			err := runArgs("-theme", "dark", "-o", out, in)

			Convey("Then it writes SVG to the output file", func() {
				So(err, ShouldBeNil)
				So(readFile(t, out), ShouldStartWith, "<svg")
			})
		})
	})
}

func TestRunStdinToStdout(t *testing.T) {
	Convey("Given source on stdin", t, func() {
		stdin := strings.NewReader("graph LR\nA --> B")
		var stdout bytes.Buffer

		Convey("When running with '-'", func() {
			err := run([]string{"-"}, stdin, &stdout, io.Discard)

			Convey("Then it writes SVG to stdout", func() {
				So(err, ShouldBeNil)
				So(stdout.String(), ShouldContainSubstring, "<svg")
			})
		})
	})
}

func TestRunBadSource(t *testing.T) {
	Convey("Given a file with invalid diagram syntax", t, func() {
		dir := t.TempDir()
		in := writeTemp(t, dir, "bad.mmd", "graph TD\nA[oops")

		Convey("When running", func() {
			err := runArgs(in)

			Convey("Then it returns an error", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}

func TestRunBatch(t *testing.T) {
	Convey("Given multiple input files", t, func() {
		dir := t.TempDir()
		a := writeTemp(t, dir, "a.mmd", "graph TD\nA-->B")
		bf := writeTemp(t, dir, "b.mmd", "pie\n\"X\" : 1")

		Convey("When running in batch mode", func() {
			err := runArgs(a, bf)

			Convey("Then each input is rendered to a sibling .svg", func() {
				So(err, ShouldBeNil)
				_, ea := os.Stat(filepath.Join(dir, "a.svg"))
				_, eb := os.Stat(filepath.Join(dir, "b.svg"))
				So(ea, ShouldBeNil)
				So(eb, ShouldBeNil)
			})
		})

		Convey("When -o is combined with multiple files", func() {
			err := runArgs("-o", filepath.Join(dir, "x.svg"), a, bf)

			Convey("Then it refuses", func() {
				So(err, ShouldEqual, errOutWithBatch)
			})
		})
	})
}

func TestRunVersion(t *testing.T) {
	Convey("Given the -version flag", t, func() {
		Convey("When running", func() {
			var stdout bytes.Buffer
			err := run([]string{"-version"}, strings.NewReader(""), &stdout, io.Discard)

			Convey("Then it prints the version without needing input", func() {
				So(err, ShouldBeNil)
				So(stdout.String(), ShouldStartWith, "mermaid ")
			})
		})
	})
}

func TestRunMissingFile(t *testing.T) {
	Convey("Given a path that does not exist", t, func() {
		Convey("When running", func() {
			err := runArgs(filepath.Join(t.TempDir(), "nope.mmd"))

			Convey("Then it returns an error", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}

func TestUsageListsEveryDiagramType(t *testing.T) {
	Convey("Given the CLI flags", t, func() {
		fs := flag.NewFlagSet("mermaid", flag.ContinueOnError)
		var out bytes.Buffer
		fs.SetOutput(&out)

		Convey("When printing usage", func() {
			usage(fs)
			text := strings.Join(strings.Fields(out.String()), " ")

			Convey("Then every type from -list-types is named", func() {
				for _, typ := range mermaid.DiagramTypes() {
					So(text, ShouldContainSubstring, typ)
				}
			})
		})
	})
}

func TestWrapList(t *testing.T) {
	Convey("Given items longer than one line", t, func() {
		items := []string{"alpha", "beta / gamma", "delta", "epsilon"}

		Convey("When wrapping at 20 columns", func() {
			got := wrapList(items, 20)

			Convey("Then lines break between items and stay within the width", func() {
				So(got, ShouldEqual, "  alpha,\n  beta / gamma,\n  delta, epsilon\n")
				for ln := range strings.SplitSeq(strings.TrimSuffix(got, "\n"), "\n") {
					So(len(ln), ShouldBeLessThanOrEqualTo, 20)
				}
			})
		})

		Convey("When an item is wider than the line", func() {
			got := wrapList([]string{"a", "abcdefghijklmnopqrstuvwxyz", "b"}, 10)

			Convey("Then it gets a line of its own", func() {
				So(got, ShouldEqual, "  a,\n  abcdefghijklmnopqrstuvwxyz,\n  b\n")
			})
		})

		Convey("When there are no items", func() {
			Convey("Then nothing is printed", func() {
				So(wrapList(nil, 20), ShouldEqual, "")
			})
		})
	})
}
