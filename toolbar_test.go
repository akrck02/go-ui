package ui

import (
	"strings"
	"testing"

	"github.com/akrck02/go-renderer/draw2d"
)

// A tool button of a setting that is on shows it without words, and a screen reader says so.
func TestAToolButtonThatIsOnShowsItAndSaysSo(t *testing.T) {
	h := readerHarness(t)
	clicks := 0
	build := func(ui *Context) {
		ui.Row(func() {
			if ui.ToolButton("lock", "", "Read-only", true) {
				clicks++
			}
			ui.ToolButton("settings", "", "Settings", false)
		})
	}
	h.frame(build)
	if fill := h.fillOver(idOf("Read-only")); fill != h.ui.Theme.PrimaryTint {
		t.Errorf("a button that is on is filled with %v, not the primary tint", fill)
	}
	if fill := h.fillOver(idOf("Settings")); fill == h.ui.Theme.PrimaryTint {
		t.Error("a button that is off is filled as one that is on")
	}
	if node := h.node("Read-only"); !node.Checked {
		t.Errorf("the reader does not say the button is on: %+v", node)
	}
	h.clickInside(idOf("Read-only"), build)
	if clicks != 1 {
		t.Errorf("a click on the button gave %d clicks", clicks)
	}
}

// Icon tabs switch between views, each named, as tabs are read.
func TestIconTabsSelectAndAreReadByTheirNames(t *testing.T) {
	h := readerHarness(t)
	view, changes := 0, 0
	build := func(ui *Context) {
		if ui.IconTabs("views", &view, []IconTab{{Icon: "list", Name: "The list"}, {Icon: "map", Name: "The map"}}) {
			changes++
		}
	}
	h.frame(build)
	if node := h.node("The list"); node.Role != TabRole || !node.Selected {
		t.Errorf("the tab selected reads %+v", node)
	}
	h.clickInside(scoped("views", "The map"), build)
	if view != 1 || changes != 1 {
		t.Fatalf("clicking the second tab chose %d, with %d changes", view, changes)
	}
	h.clickInside(scoped("views", "The map"), build)
	if changes != 1 {
		t.Error("clicking the tab already chosen changed the choice again")
	}
}

// A text that does not fit is shortened to what does, and asking again every frame costs nothing.
func TestElideShortensOnlyWhatDoesNotFit(t *testing.T) {
	h := newHarness(t)
	h.frame(func(ui *Context) {})
	text, style := "The lighthouse on the rocky island", TextStyle{}
	if fitted := h.ui.Elide(text, style, 10000); fitted != text {
		t.Errorf("a text that fits became %q", fitted)
	}
	width := h.ui.TextWidth(text, style) / 2
	shortened := h.ui.Elide(text, style, width)
	if !strings.HasSuffix(shortened, "…") || h.ui.TextWidth(shortened, style) > width {
		t.Errorf("shortened to half its width, the text is %q", shortened)
	}
	if fitted := h.ui.Elide(text, style, 0); fitted != "" {
		t.Errorf("in no room the text is %q", fitted)
	}
	if allocations := testing.AllocsPerRun(10, func() { h.ui.Elide(text, style, width) }); allocations > 0 {
		t.Errorf("shortening the same text again allocates %v times", allocations)
	}
}

// What a program paints itself takes the pointer's shape it asks for, and the arrow comes back
// when it stops asking.
func TestAProgramSetsThePointerOverWhatItPaints(t *testing.T) {
	h := newHarness(t)
	asking := true
	build := func(ui *Context) {
		ui.Paint(Layout{Width: Fixed(200), Height: Fixed(100)}, func(area draw2d.Rectangle, drawing *draw2d.List) {})
		if asking {
			ui.SetPointer(PointerText)
		}
	}
	h.moveTo(50, 50)
	h.frame(build)
	if shape := h.state.CursorShape(); shape != PointerText {
		t.Fatalf("over the painted text the pointer is %v", shape)
	}
	asking = false
	h.frame(build)
	if shape := h.state.CursorShape(); shape != PointerArrow {
		t.Errorf("once the program stops asking the pointer is %v", shape)
	}
}
