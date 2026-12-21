// Command mermaid renders Mermaid diagrams to SVG.
//
// Usage:
//
//	mermaid [flags] [input ...]
//
// With no input file (or "-"), source is read from stdin and SVG is written
// to stdout (or -o). With multiple input files, each FILE.mmd is rendered to
// FILE.svg and -o is not allowed. Pass -png (or an .png -o path) for PNG.
//
//	mermaid diagram.mmd > diagram.svg
//	echo "graph TD; A-->B" | mermaid -theme dark -o out.svg
//	mermaid a.mmd b.mmd c.mmd      # writes a.svg, b.svg, c.svg
//	mermaid -png -scale 2 -o d.png d.mmd
//	mermaid serve -addr :8080      # GET/POST; ?format=png&scale=N for PNG
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	mermaid "github.com/zkrebbekx/go-mermaid"
	"github.com/zkrebbekx/go-mermaid/raster"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

// maxServeScale bounds the ?scale= of a served PNG. The image area grows with
// the square of the scale, so an unbounded value lets one request allocate
// gigabytes.
const maxServeScale = 8

// usageWidth is the column width that the diagram list in -help wraps at.
const usageWidth = 78

var (
	errOutWithBatch = errors.New("-o cannot be used with multiple input files")
	errBadScale     = fmt.Errorf("scale must be a number in (0, %d]", maxServeScale)
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "mermaid:", err)
		os.Exit(1)
	}
}

// output says how to turn diagram source into bytes and where they go.
type output struct {
	opts  []mermaid.Option
	png   bool
	scale float64
}

// render produces SVG or PNG bytes for src.
func (o output) render(src string) ([]byte, error) {
	if o.png {
		return raster.PNG(src, o.scale, o.opts...)
	}
	return mermaid.Render(src, o.opts...)
}

// ext is the file extension of the output format.
func (o output) ext() string {
	if o.png {
		return ".png"
	}
	return ".svg"
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) >= 1 && args[0] == "serve" {
		return serve(args[1:], stderr)
	}

	fs := flag.NewFlagSet("mermaid", flag.ContinueOnError)
	fs.SetOutput(stderr)
	theme := fs.String("theme", "default", "color theme: default, dark, neutral")
	out := fs.String("o", "", "output file (single-input mode only; default stdout)")
	padding := fs.Float64("padding", 16, "outer padding in pixels")
	showVersion := fs.Bool("version", false, "print version and exit")
	listThemes := fs.Bool("list-themes", false, "list available themes and exit")
	listTypes := fs.Bool("list-types", false, "list supported diagram types and exit")
	pngOut := fs.Bool("png", false, "output PNG instead of SVG")
	scale := fs.Float64("scale", 1, "PNG scale factor")
	fs.Usage = func() { usage(fs) }
	if err := fs.Parse(args); err != nil {
		return err
	}

	switch {
	case *showVersion:
		_, err := fmt.Fprintln(stdout, "mermaid", version)
		return err
	case *listThemes:
		return printLines(stdout, mermaid.Themes())
	case *listTypes:
		return printLines(stdout, mermaid.DiagramTypes())
	}

	o := output{
		opts: []mermaid.Option{
			mermaid.WithTheme(mermaid.Theme(*theme)),
			mermaid.WithPadding(*padding),
		},
		png:   *pngOut || strings.HasSuffix(*out, ".png"),
		scale: *scale,
	}

	inputs := fs.Args()
	if len(inputs) > 1 {
		if *out != "" {
			return errOutWithBatch
		}
		return renderBatch(inputs, o, stderr)
	}

	src, err := readInput(firstArg(inputs), stdin)
	if err != nil {
		return err
	}
	data, err := o.render(string(src))
	if err != nil {
		return err
	}
	if *out == "" || *out == "-" {
		_, err = stdout.Write(data)
		return err
	}
	return writeFile(*out, data)
}

// serve runs the render HTTP server until it fails.
func serve(args []string, stderr io.Writer) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", ":8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           renderHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if _, err := fmt.Fprintln(stderr, "mermaid serving on", *addr); err != nil {
		return err
	}
	return srv.ListenAndServe()
}

func printLines(w io.Writer, lines []string) error {
	for _, l := range lines {
		if _, err := fmt.Fprintln(w, l); err != nil {
			return err
		}
	}
	return nil
}

// renderBatch renders each input file to a sibling .svg or .png file.
func renderBatch(files []string, o output, stderr io.Writer) error {
	for _, f := range files {
		src, err := os.ReadFile(filepath.Clean(f))
		if err != nil {
			return err
		}
		data, err := o.render(string(src))
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		dst := strings.TrimSuffix(f, filepath.Ext(f)) + o.ext()
		if err := writeFile(dst, data); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(stderr, "wrote", dst); err != nil {
			return err
		}
	}
	return nil
}

// writeFile writes data to path with os.Create, so the file mode follows the
// user's umask like any other command's output.
func writeFile(path string, data []byte) error {
	f, err := os.Create(filepath.Clean(path))
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// renderHandler renders the request body (POST) or ?src= (GET) to SVG, or to
// PNG when ?format=png. Optional queries: ?theme=, ?scale= (PNG).
func renderHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		src, err := requestSource(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		o := output{scale: 1}
		if t := r.URL.Query().Get("theme"); t != "" {
			o.opts = append(o.opts, mermaid.WithTheme(mermaid.Theme(t)))
		}
		if r.URL.Query().Get("format") == "png" {
			o.png = true
			if o.scale, err = requestScale(r); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		data, err := o.render(src)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		contentType := "image/svg+xml"
		if o.png {
			contentType = "image/png"
		}
		h := w.Header()
		h.Set("Content-Type", contentType)
		// The SVG is built from the request, so a browser must never sniff
		// it as HTML or run anything inside it.
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		_, _ = w.Write(data) //nolint:gosec // G705: the headers above stop the browser from running the response.
	}
}

// requestSource returns ?src= for GET and the body, up to 1 MiB, otherwise.
func requestSource(r *http.Request) (string, error) {
	if r.Method == http.MethodGet {
		return r.URL.Query().Get("src"), nil
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	return string(body), err
}

// requestScale returns ?scale=, 1 when it is absent.
func requestScale(r *http.Request) (float64, error) {
	q := r.URL.Query().Get("scale")
	if q == "" {
		return 1, nil
	}
	s, err := strconv.ParseFloat(q, 64)
	if err != nil || s <= 0 || s > maxServeScale {
		return 0, errBadScale
	}
	return s, nil
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(filepath.Clean(path))
}

func firstArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func usage(fs *flag.FlagSet) {
	_, _ = fmt.Fprintf(fs.Output(), `mermaid %s - render Mermaid diagrams to SVG (pure Go)

Usage:
  mermaid [flags] [input ...]

Supported diagrams:
%s
Flags:
`, version, wrapList(mermaid.DiagramTypes(), usageWidth))
	fs.PrintDefaults()
}

// wrapList joins items with ", " into lines indented by two spaces that fit in
// width columns where possible. It breaks only between items, so an item
// longer than width gets a line of its own.
func wrapList(items []string, width int) string {
	const indent = "  "
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	line := indent
	for i, it := range items {
		if i < len(items)-1 {
			it += ","
		}
		if line != indent && len(line)+1+len(it) > width {
			b.WriteString(line + "\n")
			line = indent
		}
		if line != indent {
			line += " "
		}
		line += it
	}
	b.WriteString(line + "\n")
	return b.String()
}
