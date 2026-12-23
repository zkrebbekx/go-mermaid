package sequence

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestBuilder(t *testing.T) {
	Convey("Given a builder with a frame left open and a stray section and close", t, func() {
		b := NewBuilder("Built")
		b.Section("ignored")
		b.CloseFrame()
		b.Participant("A", "Alice", KindActor)
		again := b.Participant("A", "Other", KindParticipant)
		b.OpenFrame("loop", "always")
		b.Message(&Message{From: "A", To: "B", Text: "hi", Arrow: Arrow{Head: HeadArrow}, Activate: true, Creates: "B"})
		b.Section("then")
		b.Note(&Note{Pos: NoteOver, Of: []string{"A", "B"}, Text: "n"})
		b.Deactivate("B")
		b.Activate("A")

		Convey("When the diagram is taken and rendered", func() {
			d := b.Diagram()
			out := RenderDiagram(d, defaultOptions())

			Convey("Then the open frame is closed and the first declaration wins", func() {
				So(again.Label, ShouldEqual, "Alice")
				So(b.Has("B"), ShouldBeTrue)
				So(d.participant("B").Created, ShouldBeTrue)
				So(len(d.Frames), ShouldEqual, 1)
				So(len(d.Frames[0].Sections), ShouldEqual, 1)
				So(d.items[len(d.items)-1].kind, ShouldEqual, itFrameEnd)
				So(wellFormed(out), ShouldBeNil)
				So(string(out), ShouldContainSubstring, ">Built<")
			})
		})
	})
}
