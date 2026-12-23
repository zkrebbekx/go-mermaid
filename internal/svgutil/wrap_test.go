package svgutil

import (
	"strings"
	"testing"
	"unicode/utf8"

	. "github.com/smartystreets/goconvey/convey"
)

func TestWrap(t *testing.T) {
	Convey("Given a long sentence", t, func() {
		long := "A very long label that goes on and on to see how the renderer wraps or does not wrap long text"

		Convey("When it is wrapped to 200 px", func() {
			lines := FaceSans.Wrap(long, 16, 200)

			Convey("Then it takes several lines, each at most 200 px, with no word lost", func() {
				So(len(lines), ShouldBeGreaterThanOrEqualTo, 3)
				for _, l := range lines {
					So(FaceSans.Width(l, 16), ShouldBeLessThanOrEqualTo, 200)
				}
				So(strings.Join(lines, " "), ShouldEqual, long)
			})
		})
	})

	Convey("Given labels with explicit line breaks", t, func() {
		cases := []struct {
			in   string
			want int
		}{
			{"one<br>two", 2}, {"one<BR/>two", 2}, {"one<br />two", 2}, {`one\ntwo`, 2}, {"one\ntwo\nthree", 3}, {"", 1},
		}

		for _, c := range cases {
			Convey("When "+c.in+" is wrapped", func() {
				got := FaceSans.Wrap(c.in, 16, 200)

				Convey("Then it breaks at each explicit break", func() {
					So(got, ShouldHaveLength, c.want)
				})
			})
		}
	})

	Convey("Given long tokens", t, func() {
		Convey("When a 200-letter word is wrapped to 100 px", func() {
			got := FaceSans.Wrap(strings.Repeat("x", 200), 16, 100)

			Convey("Then it is never cut between letters", func() {
				So(got, ShouldHaveLength, 1)
			})
		})

		Convey("When a URL far wider than 150 px is wrapped", func() {
			url := "https://identity.example.com/realms/organisation/protocol/openid-connect/auth"
			got := FaceSans.Wrap(url, 16, 150)

			Convey("Then it breaks only after its slashes and hyphens, with no text lost", func() {
				So(len(got), ShouldBeGreaterThanOrEqualTo, 2)
				So(strings.Join(got, ""), ShouldEqual, url)
				for _, l := range got[:len(got)-1] {
					So(strings.HasSuffix(l, "/") || strings.HasSuffix(l, "-"), ShouldBeTrue)
				}
			})
		})

		Convey("When a word a little too wide is wrapped", func() {
			got := FaceSans.Wrap("DIGIN_DATA_DIR/files", 16, 120)

			Convey("Then it stays whole", func() {
				So(got, ShouldHaveLength, 1)
			})
		})
	})
}

func TestWrapBreaksAfterHyphens(t *testing.T) {
	Convey("Given text with hyphenated words", t, func() {
		text := "OnFailure=: digin-backup-failed.service, make backup-failed"

		Convey("When it is wrapped to 120 px", func() {
			got := FaceSans.Wrap(text, 16, 120)

			Convey("Then no line is far too wide, no text is lost and a line ends after a hyphen", func() {
				hyphen := false
				for _, l := range got {
					So(FaceSans.Width(l, 16), ShouldBeLessThanOrEqualTo, 120*1.5)
					hyphen = hyphen || strings.HasSuffix(l, "-")
				}
				So(strings.ReplaceAll(strings.Join(got, ""), " ", ""), ShouldEqual, strings.ReplaceAll(text, " ", ""))
				So(hyphen, ShouldBeTrue)
			})
		})
	})
}

func TestWrapHard(t *testing.T) {
	tests := []struct {
		name string
		in   string
		max  float64
		want []string
	}{
		{
			"a sentence", "The internal Microsoft Exchange e-mail system.", 220,
			[]string{"The internal Microsoft Exchange", "e-mail system."},
		},
		{"explicit breaks", "a<br>b", 200, []string{"a", "b"}},
		{"empty text", "", 200, []string{""}},
	}

	Convey("Given text to fit in a box", t, func() {
		for _, tc := range tests {
			Convey("When "+tc.name+" is wrapped hard", func() {
				got := FaceSans.WrapHard(tc.in, 14, tc.max)

				Convey("Then words fill each line, and no line is wider than the box", func() {
					So(got, ShouldResemble, tc.want)
					for _, l := range got {
						So(FaceSans.Width(l, 14), ShouldBeLessThanOrEqualTo, tc.max)
					}
				})
			})
		}
	})
}

func TestCutIsLinear(t *testing.T) {
	Convey("Given a word of 50000 combining marks and 50000 letters", t, func() {
		word := strings.Repeat("\u0301", 50000) + strings.Repeat("x", 50000)

		Convey("When it is wrapped hard to 100 px", func() {
			got := FaceSans.WrapHard(word, 14, 100)

			Convey("Then it returns without losing text", func() {
				So(strings.Join(got, ""), ShouldEqual, word)
			})
		})
	})
}

func TestWrapHardLongTokens(t *testing.T) {
	tests := []struct {
		name string
		in   string
		max  float64
		want []string
	}{
		{"a word wider than the box", "xxxxxxxxxxxxxxxxxxxx", 60, []string{"xxxxxxxxxxxxxxxxxxxx"}},
		{"a path", "/var/lib/app/data", 60, []string{"/var/lib/", "app/data"}},
		{"an identifier with underscores", "svc_auth_gateway_primary", 90, []string{"svc_auth_", "gateway_", "primary"}},
		{
			"a short word before a long path", "see /.well-known/oauth-protected-resource", 120,
			[]string{"see /.well-known/", "oauth-protected-", "resource"},
		},
		{"wide characters", "東京都渋谷区神南一丁目", 60, []string{"東京都渋", "谷区神南", "一丁目"}},
	}

	Convey("Given tokens wider than their box", t, func() {
		for _, tc := range tests {
			Convey("When "+tc.name+" is wrapped hard", func() {
				got := FaceSans.WrapHard(tc.in, 14, tc.max)

				Convey("Then it breaks only after '/', '-' or '_', or beside a wide character", func() {
					So(got, ShouldResemble, tc.want)
				})
			})
		}
	})
}

// splitsLetters reports whether a line break in lines falls between two
// letters, and not at a space, after '/', '-' or '_', or beside a wide
// character.
func splitsLetters(text string, lines []string) bool {
	rest := text
	for _, l := range lines[:len(lines)-1] {
		rest = strings.TrimLeft(rest[len(l):], " ")
		if strings.HasPrefix(text[len(text)-len(rest)-1:], " ") {
			continue
		}
		last, _ := utf8.DecodeLastRuneInString(l)
		next, _ := utf8.DecodeRuneInString(rest)
		if !isSoftBreak(last) && !isWide(last) && !isWide(next) {
			return true
		}
	}
	return false
}

func TestWrapNeverSplitsLetters(t *testing.T) {
	texts := []string{
		"401, WWW-Authenticate points to /.well-known/oauth-protected-resource",
		"authorization_servers: https://auth.example.com/realms/main",
		strings.Repeat("abcdefghij", 40) + " tail",
		"DIGIN_DATA_DIR/files/attachments/2024/very-long-file-name_with_parts.tar.gz",
		"日本語のテキストは空白なしで続きます",
	}

	Convey("Given texts with paths, identifiers, long words and wide characters", t, func() {
		Convey("When each is wrapped by both wrappers to 30, 60, 120 and 200 px", func() {
			Convey("Then no text is lost and no break falls between two letters", func() {
				for _, text := range texts {
					for _, w := range []float64{30, 60, 120, 200} {
						for _, lines := range [][]string{FaceSans.Wrap(text, 14, w), FaceSans.WrapHard(text, 14, w)} {
							So(strings.Join(strings.Fields(strings.Join(lines, " ")), ""), ShouldEqual, strings.Join(strings.Fields(text), ""))
							So(splitsLetters(text, lines), ShouldBeFalse)
						}
					}
				}
			})
		})
	})
}

func TestBoldWidth(t *testing.T) {
	Convey("Given text in each face", t, func() {
		Convey("When it is measured regular and bold", func() {
			Convey("Then bold sans text is at least as wide, and lower case clearly wider", func() {
				for _, s := range []string{"Section name", "WWW", "il1", "日本語 ok"} {
					So(FaceSans.BoldWidth(s, 14), ShouldBeGreaterThan, FaceSans.Width(s, 14)*0.99)
				}
				So(FaceSans.BoldWidth("Planning and design", 14), ShouldBeGreaterThanOrEqualTo, FaceSans.Width("Planning and design", 14)*1.05)
			})

			Convey("Then bold Courier keeps its pitch", func() {
				So(FaceMono.BoldWidth("abc", 10), ShouldEqual, FaceMono.Width("abc", 10))
			})
		})
	})
}

func TestWrapWithin(t *testing.T) {
	Convey("Given one word far wider than the room for it", t, func() {
		f := FaceFor("sans-serif")
		word := strings.Repeat("Unbreakable", 8)

		Convey("When it is wrapped within 120 at 14px", func() {
			lines := f.WrapWithin(word, 14, 120)

			Convey("Then it is cut into lines that fit, losing nothing", func() {
				So(len(lines), ShouldBeGreaterThan, 1)
				for _, l := range lines {
					So(f.Width(l, 14), ShouldBeLessThanOrEqualTo, 120)
				}
				So(strings.Join(lines, ""), ShouldEqual, word)
			})
		})

		Convey("When it is wrapped with no limit", func() {
			lines := f.WrapWithin(word, 14, 0)

			Convey("Then it stays whole", func() {
				So(lines, ShouldResemble, []string{word})
			})
		})
	})
}
