package raster

// Version identifies the PNG output of this package. Bump it in every change
// that alters the pixels RasterizeSVG draws for the same SVG, then run
//
//	go test ./raster -run TestPinnedPixels -update
//	go run ./internal/gallery/cmd
//
// The README gallery records this number, so its -check reports every image
// as stale until it is regenerated. TestPinnedPixels fails when the pixels
// change but the number does not.
const Version = 4
