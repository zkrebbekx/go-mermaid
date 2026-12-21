package gallery

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/raster"
)

// repoPath resolves a path relative to the repository root, which is two
// levels above this package.
func repoPath(parts ...string) string {
	return filepath.Join(append([]string{"..", ".."}, parts...)...)
}

func sourceDir() string { return repoPath("testdata", "golden") }
func targetDir() string { return repoPath("docs", "gallery") }

func TestGalleryIsUpToDate(t *testing.T) {
	Convey("Given the committed README images", t, func() {
		stale, err := Stale(sourceDir(), targetDir())

		Convey("When checking them against the renderer", func() {
			Convey("Then none was rendered from a different diagram", func() {
				So(err, ShouldBeNil)
				So(stale, ShouldBeEmpty)
			})
		})
	})

	Convey("Given the manifest", t, func() {
		recorded, err := ReadManifest(filepath.Join(targetDir(), ManifestName))

		Convey("When reading it", func() {
			Convey("Then it records the raster version and one digest per gallery image", func() {
				So(err, ShouldBeNil)
				So(recorded[rasterKey], ShouldEqual, strconv.Itoa(raster.Version))
				So(len(recorded), ShouldEqual, len(Names())+1)
				for _, name := range Names() {
					So(recorded[name], ShouldNotBeEmpty)
				}
			})
		})
	})

	Convey("Given every gallery image file", t, func() {
		Convey("When looking for it on disk", func() {
			Convey("Then it exists and holds PNG data", func() {
				for _, name := range Names() {
					data, err := os.ReadFile(filepath.Clean(filepath.Join(targetDir(), name+".png")))
					So(err, ShouldBeNil)
					So(bytes.HasPrefix(data, []byte("\x89PNG")), ShouldBeTrue)
				}
			})
		})
	})
}

func TestRenderIsDeterministic(t *testing.T) {
	Convey("Given the same fixtures rendered twice", t, func() {
		first, err1 := Render(sourceDir())
		second, err2 := Render(sourceDir())

		Convey("When comparing the SVG digests", func() {
			Convey("Then they match, so drift always means a real change", func() {
				So(err1, ShouldBeNil)
				So(err2, ShouldBeNil)
				So(len(first), ShouldEqual, len(Names()))
				for i := range first {
					So(first[i].Digest, ShouldEqual, second[i].Digest)
				}
			})
		})
	})
}

func TestGalleryErrors(t *testing.T) {
	Convey("Given a missing source directory", t, func() {
		_, err := Render(filepath.Join("does", "not", "exist"))

		Convey("Then it reports the failure instead of writing nothing quietly", func() {
			So(err, ShouldNotBeNil)
		})
	})

	Convey("Given a missing manifest", t, func() {
		recorded, err := ReadManifest(filepath.Join(t.TempDir(), "absent.txt"))

		Convey("Then it reads as empty rather than failing", func() {
			So(err, ShouldBeNil)
			So(recorded, ShouldBeEmpty)
		})
	})

	Convey("Given a target directory with no images", t, func() {
		stale, err := Stale(sourceDir(), t.TempDir())

		Convey("Then every image is reported stale", func() {
			So(err, ShouldBeNil)
			So(len(stale), ShouldEqual, len(Names()))
		})
	})
}

func TestRasterVersionMakesImagesStale(t *testing.T) {
	Convey("Given gallery images drawn by an older raster version", t, func() {
		dir := t.TempDir()
		So(Write(sourceDir(), dir), ShouldBeNil)
		root, err := os.OpenRoot(dir)
		So(err, ShouldBeNil)
		defer func() { _ = root.Close() }()
		data, err := root.ReadFile(ManifestName)
		So(err, ShouldBeNil)
		old := bytes.Replace(data, []byte(rasterKey+" "+strconv.Itoa(raster.Version)), []byte(rasterKey+" 0"), 1)
		So(bytes.Equal(old, data), ShouldBeFalse)
		So(root.WriteFile(ManifestName, old, 0o600), ShouldBeNil)

		Convey("When checking them", func() {
			stale, err := Stale(sourceDir(), dir)

			Convey("Then every image is stale, though no SVG changed", func() {
				So(err, ShouldBeNil)
				So(stale, ShouldHaveLength, len(Names()))
			})
		})
	})
}
