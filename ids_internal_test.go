package mermaid

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

// regexRefs is what the expression prefixIDs used before refs replaced it
// finds in svg: the reference that refs must match.
func regexRefs(svg []byte) []ref {
	re := regexp.MustCompile(`\bid="([^"]*)"|url\(#([^)]*)\)`)
	var out []ref
	for _, m := range re.FindAllSubmatchIndex(svg, -1) {
		if m[2] >= 0 {
			out = append(out, ref{start: m[0], end: m[1], name: svg[m[2]:m[3]]})
		} else {
			out = append(out, ref{start: m[0], end: m[1], name: svg[m[4]:m[5]], isURL: true})
		}
	}
	return out
}

func TestRefsMatchRegex(t *testing.T) {
	Convey("Given every golden SVG and some awkward strings", t, func() {
		inputs := [][]byte{
			[]byte(`grid="a" id="x" data-id="y" _id="z" id="" url(#) url(#q`),
			[]byte(`id="url(#a)" url(#id="b") id="c`),
			[]byte(`<path d="x" marker-end="url(#a-b)"/><marker id="a-b">`),
			[]byte(``),
		}
		files, err := filepath.Glob(filepath.Join("testdata", "golden", "*.svg"))
		So(err, ShouldBeNil)
		So(files, ShouldNotBeEmpty)
		root, err := os.OpenRoot(filepath.Join("testdata", "golden"))
		So(err, ShouldBeNil)
		defer func() { _ = root.Close() }()
		for _, f := range files {
			b, readErr := root.ReadFile(filepath.Base(f))
			So(readErr, ShouldBeNil)
			inputs = append(inputs, b)
		}

		Convey("When the refs are listed by refs and by the regular expression", func() {
			Convey("Then both find the same refs in the same order", func() {
				for _, in := range inputs {
					So(slices.Collect(refs(in)), ShouldResemble, regexRefs(in))
				}
			})
		})
	})
}

func FuzzRefs(f *testing.F) {
	f.Add([]byte(`<marker id="a"/><path marker-end="url(#a)"/>`))
	f.Add([]byte(`grid="a" id="x" url(#y`))
	f.Fuzz(func(t *testing.T, svg []byte) {
		if got, want := slices.Collect(refs(svg)), regexRefs(svg); !reflect.DeepEqual(got, want) {
			t.Fatalf("refs(%q) = %v, want %v", svg, got, want)
		}
	})
}
