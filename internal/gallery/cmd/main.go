// Command gallery regenerates the README example images. Run it from the
// repository root after any change that alters rendering:
//
//	go run ./internal/gallery/cmd
//
// With -check it reports any image whose source diagram now renders
// differently, without writing. CI uses that form.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/gallery"
)

var errStale = errors.New("these images are out of date, run `go run ./internal/gallery/cmd`")

func main() {
	check := flag.Bool("check", false, "report drift instead of writing")
	source := flag.String("source", filepath.Join("testdata", "golden"), "directory holding the .mmd fixtures")
	target := flag.String("target", filepath.Join("docs", "gallery"), "directory holding the .png images")
	flag.Parse()

	run := gallery.Write
	if *check {
		run = checkStale
	}
	if err := run(*source, *target); err != nil {
		fmt.Fprintln(os.Stderr, "gallery:", err)
		os.Exit(1)
	}
}

// checkStale reports every image whose source now renders differently.
func checkStale(source, target string) error {
	stale, err := gallery.Stale(source, target)
	if err != nil {
		return err
	}
	if len(stale) > 0 {
		return fmt.Errorf("%w:\n  %s", errStale, strings.Join(stale, "\n  "))
	}
	return nil
}
