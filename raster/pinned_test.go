package raster_test

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/raster"
)

// TestMain registers -update, which rewrites the expected files from the
// current output instead of comparing against them.
func TestMain(m *testing.M) {
	flag.Bool("update", false, "write the pinned image for a new raster.Version")
	m.Run()
}

// updating reports whether the test run was given -update.
func updating() bool {
	f := flag.Lookup("update")
	return f != nil && f.Value.String() == "true"
}

// pinnedSource uses the features the rasterizer draws itself or works around:
// rounded and plain shapes, strokes at several widths, dashes, text, edge
// labels and their backgrounds, every end marker, linkStyle colour and a
// subgraph.
const pinnedSource = `flowchart LR
  subgraph S [Group]
    A([Start]) -- label --> B{Choice}
  end
  B -.-> C((Round))
  B ==> D[Plain]
  C x--o D
  D --> E[(Store)]
  linkStyle 3 stroke:#d00,stroke-width:3px`

// pinnedPath is the image for the current raster.Version.
func pinnedPath() string {
	return filepath.Join("testdata", fmt.Sprintf("pinned-v%d.png", raster.Version))
}

// differs reports whether two images of one size differ by more than the
// antialiasing noise between CPU architectures. That noise moves a channel by
// a few levels at the edges of shapes. A real change to the output moves
// whole strokes, fills or glyphs.
func differs(a, b image.Image) (changed bool, detail string) {
	if a.Bounds() != b.Bounds() {
		return true, fmt.Sprintf("size %v, pinned %v", a.Bounds(), b.Bounds())
	}
	const level = 48 // of 255, per channel
	const allowed = 0.002
	bad, total := 0, 0
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			total++
			c1 := [4]uint32{}
			c2 := [4]uint32{}
			c1[0], c1[1], c1[2], c1[3] = a.At(x, y).RGBA()
			c2[0], c2[1], c2[2], c2[3] = b.At(x, y).RGBA()
			for i := range c1 {
				d := int(c1[i]>>8) - int(c2[i]>>8)
				if d > level || d < -level {
					bad++
					break
				}
			}
		}
	}
	return float64(bad)/float64(total) > allowed, fmt.Sprintf("%d of %d pixels differ", bad, total)
}

func TestPinnedPixels(t *testing.T) {
	Convey("Given a diagram that uses every rasterizer feature", t, func() {
		out, err := raster.PNG(pinnedSource, 2)
		So(err, ShouldBeNil)
		got, err := png.Decode(bytes.NewReader(out))
		So(err, ShouldBeNil)

		if updating() {
			// A pinned image is never replaced: new output needs a new
			// raster.Version, so the gallery check sees the change.
			_, statErr := os.Stat(pinnedPath())
			So(os.IsNotExist(statErr), ShouldBeTrue)
			So(os.MkdirAll(filepath.Dir(pinnedPath()), 0o750), ShouldBeNil)
			So(os.WriteFile(pinnedPath(), out, 0o600), ShouldBeNil)
		}

		Convey("When it is compared with the image pinned for raster.Version", func() {
			data, err := os.ReadFile(pinnedPath())
			So(err, ShouldBeNil)
			want, err := png.Decode(bytes.NewReader(data))
			So(err, ShouldBeNil)

			Convey("Then the pixels match; if not, bump raster.Version", func() {
				changed, detail := differs(got, want)
				So(detail, ShouldNotBeEmpty)
				if changed {
					t.Logf("PNG output changed (%s). Bump raster.Version, then run "+
						"`go test ./raster -run TestPinnedPixels -update` and `go run ./internal/gallery/cmd`.", detail)
				}
				So(changed, ShouldBeFalse)
			})
		})
	})
}
