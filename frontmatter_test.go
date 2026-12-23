package mermaid

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestParseFrontmatter(t *testing.T) {
	Convey("Given source with a title front-matter block", t, func() {
		src := "---\ntitle: My Diagram\n---\ngraph TD\nA-->B"

		Convey("When parsing front-matter", func() {
			fm, body := parseFrontmatter(src)

			Convey("Then the title is extracted and stripped from the body", func() {
				So(fm.title, ShouldEqual, "My Diagram")
				So(body, ShouldStartWith, "graph TD")
				So(body, ShouldNotContainSubstring, "title:")
			})
		})
	})

	Convey("Given source without front-matter", t, func() {
		Convey("When parsing", func() {
			fm, body := parseFrontmatter("graph TD\nA-->B")

			Convey("Then the title is empty and body is unchanged", func() {
				So(fm.title, ShouldEqual, "")
				So(body, ShouldEqual, "graph TD\nA-->B")
			})
		})
	})

	Convey("Given a quoted title", t, func() {
		Convey("When parsing", func() {
			fm, _ := parseFrontmatter("---\ntitle: \"Quoted Title\"\n---\ngraph TD\nA-->B")

			Convey("Then surrounding quotes are removed", func() {
				So(fm.title, ShouldEqual, "Quoted Title")
			})
		})
	})

	Convey("Given unterminated front-matter", t, func() {
		Convey("When parsing", func() {
			fm, body := parseFrontmatter("---\ntitle: X\ngraph TD")

			Convey("Then the whole source is treated as body", func() {
				So(fm.title, ShouldEqual, "")
				So(body, ShouldContainSubstring, "---")
			})
		})
	})
}

func TestFrontmatterConfig(t *testing.T) {
	Convey("Given front matter with nested config keys, a comment and quoted values", t, func() {
		src := "---\ntitle: Budget\n# a comment\nconfig:\n  theme: 'forest'\n  treemap:\n    valueFormat: '$0,0'\n    showValues: false\n  other: \"x\"\nextra:\n  ignored: 1\n---\ntreemap\n\"A\": 1"

		Convey("When parsing front-matter", func() {
			fm, body := parseFrontmatter(src)

			Convey("Then each scalar under config is a dotted key, quotes removed", func() {
				So(fm.title, ShouldEqual, "Budget")
				So(fm.config, ShouldResemble, map[string]string{
					"theme":               "forest",
					"treemap.valueFormat": "$0,0",
					"treemap.showValues":  "false",
					"other":               "x",
				})
				So(body, ShouldStartWith, "treemap")
			})
		})
	})
}
