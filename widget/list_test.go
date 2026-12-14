package widget

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/color"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/matryer/is"
)

func TestList_SelectedEntry_Initial(t *testing.T) {
	is := is.New(t)

	entries := []interface{}{"first", "second", "third"}

	list := newList(t,
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}),

		ListOpts.EntrySelectedHandler(func(_ *ListEntrySelectedEventArgs) {
			is.Fail() // event fired without previous action
		}))

	is.Equal(list.SelectedEntry(), nil)
}

func TestList_NoSliderOpts(t *testing.T) {
	entries := []interface{}{"first", "second", "third"}
	_ = NewList(
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}),

		ListOpts.EntrySelectedHandler(func(_ *ListEntrySelectedEventArgs) {
		}),
		ListOpts.ScrollContainerImage(&ScrollContainerImage{
			Idle:     newNineSliceEmpty(t),
			Disabled: newNineSliceEmpty(t),
			Mask:     newNineSliceEmpty(t),
		}),

		ListOpts.HideHorizontalSlider(),
		ListOpts.HideVerticalSlider(),

		ListOpts.EntryFontFace(loadFont(t)),

		ListOpts.EntryColor(&ListEntryColor{
			Unselected:                 color.Transparent,
			Selected:                   color.Transparent,
			DisabledUnselected:         color.Transparent,
			DisabledSelected:           color.Transparent,
			SelectedBackground:         color.Transparent,
			DisabledSelectedBackground: color.Transparent,
		}),
	)
}

func TestList_SetSelectedEntry(t *testing.T) {
	is := is.New(t)

	entries := []interface{}{"first", "second", "third"}

	var eventArgs *ListEntrySelectedEventArgs
	numEvents := 0

	list := newList(t,
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}),

		ListOpts.EntrySelectedHandler(func(args *ListEntrySelectedEventArgs) {
			eventArgs = args
			numEvents++
		}))

	list.SetSelectedEntry(entries[1])
	event.ExecuteDeferred()

	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(list.SelectedEntry(), entries[1])

	list.SetSelectedEntry(entries[1])
	event.ExecuteDeferred()

	is.Equal(numEvents, 1)
}

func TestList_Validate_KeepsSelectionQuietly(t *testing.T) {
	is := is.New(t)

	entries := []interface{}{"first", "second", "third"}
	numEvents := 0

	list := newList(t,
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}),

		ListOpts.EntrySelectedHandler(func(_ *ListEntrySelectedEventArgs) {
			numEvents++
		}))

	list.SetSelectedEntry(entries[1])
	event.ExecuteDeferred()
	is.Equal(numEvents, 1)

	// Built again, as when added back to a tree: still selected, and
	// not selected anew.
	list.Validate()
	event.ExecuteDeferred()
	is.Equal(numEvents, 1)
	is.Equal(list.SelectedEntry(), entries[1])
}

func TestList_UpdateEntry(t *testing.T) {
	is := is.New(t)

	type listEntry struct {
		label string
	}

	entries := []interface{}{
		&listEntry{label: "first"},
		&listEntry{label: "second"},
		&listEntry{label: "third"},
	}

	list := newList(t,
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			return e.(*listEntry).label
		}),
	)

	oldButton := list.buttons[1]
	entry := entries[1].(*listEntry)

	is.Equal(list.buttons[1].Text().Label, "second")

	entry.label = "updated"

	is.Equal(list.buttons[1].Text().Label, "second")

	list.UpdateEntry(entry)

	is.True(list.buttons[1] != oldButton)
	is.Equal(list.buttons[1].Text().Label, "updated")
}

func TestList_EntrySelectedEvent_IncludesList(t *testing.T) {
	is := is.New(t)

	entries := []interface{}{"first", "second", "third"}

	var eventArgs *ListEntrySelectedEventArgs
	var selectedEntry interface{}

	list := newList(t,
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}),

		ListOpts.EntrySelectedHandler(func(args *ListEntrySelectedEventArgs) {
			eventArgs = args
			selectedEntry = args.List.SelectedEntry()
		}))

	list.SetSelectedEntry(entries[1])
	event.ExecuteDeferred()

	is.Equal(eventArgs.List, list)
	is.Equal(selectedEntry, entries[1])
}

func TestList_EntrySelectedEvent_User(t *testing.T) {
	is := is.New(t)

	entries := []interface{}{"first", "second", "third"}

	var eventArgs *ListEntrySelectedEventArgs
	numEvents := 0

	list := newList(t,
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}),

		ListOpts.EntrySelectedHandler(func(args *ListEntrySelectedEventArgs) {
			eventArgs = args
			numEvents++
		}))

	leftMouseButtonClick(list.buttons[1], t)

	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(list.SelectedEntry(), entries[1])

	leftMouseButtonClick(list.buttons[1], t)

	is.Equal(numEvents, 1)
}

func TestList_EntrySelectedEvent_User_AllowReselect(t *testing.T) {
	is := is.New(t)

	entries := []interface{}{"first", "second", "third"}

	var eventArgs *ListEntrySelectedEventArgs
	numEvents := 0

	list := newList(t,
		ListOpts.Entries(entries),

		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}),

		ListOpts.AllowReselect(),

		ListOpts.EntrySelectedHandler(func(args *ListEntrySelectedEventArgs) {
			eventArgs = args
			numEvents++
		}))

	leftMouseButtonClick(list.buttons[1], t)

	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(list.SelectedEntry(), entries[1])

	leftMouseButtonClick(list.buttons[1], t)

	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(eventArgs.PreviousEntry, entries[1])
	is.Equal(list.SelectedEntry(), entries[1])

	is.Equal(numEvents, 2)
}

func TestList_Entries_SortedOnCreate(t *testing.T) {
	is := is.New(t)

	list := newList(t,
		ListOpts.Entries([]interface{}{"third", "first", "second"}),
		ListOpts.EntrySortFunc(func(a, b any) int {
			left := a.(string)
			right := b.(string)
			switch {
			case left < right:
				return -1
			case left > right:
				return 1
			default:
				return 0
			}
		}),
		ListOpts.EntryLabelFunc(func(e interface{}) string {
			return e.(string)
		}),
	)

	is.Equal(list.Entries()[0], "first")
	is.Equal(list.Entries()[1], "second")
	is.Equal(list.Entries()[2], "third")
	is.Equal(list.buttons[0].Text().Label, "first")
	is.Equal(list.buttons[1].Text().Label, "second")
	is.Equal(list.buttons[2].Text().Label, "third")
}

func TestList_AddEntry_ResortsAndReusesButtons(t *testing.T) {
	is := is.New(t)

	list := newList(t,
		ListOpts.Entries([]interface{}{2, 4}),
		ListOpts.EntrySortFunc(func(a, b any) int {
			return a.(int) - b.(int)
		}),
		ListOpts.EntryLabelFunc(func(e interface{}) string {
			return strconv.Itoa(e.(int))
		}),
	)

	button2 := list.buttons[0]
	button4 := list.buttons[1]

	list.AddEntry(3)

	is.Equal(list.Entries()[0], 2)
	is.Equal(list.Entries()[1], 3)
	is.Equal(list.Entries()[2], 4)
	is.Equal(list.buttons[0], button2)
	is.Equal(list.buttons[2], button4)
	is.Equal(list.buttons[1].Text().Label, "3")

	children := list.listContent.Children()
	is.Equal(children[0], button2)
	is.Equal(children[1], list.buttons[1])
	is.Equal(children[2], button4)
}

func TestList_EntryAt(t *testing.T) {
	is := is.New(t)

	list := newList(t,
		ListOpts.Entries([]interface{}{"first", "second"}),
		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}))
	list.GetWidget().Rect = image.Rect(0, 0, 100, 40)
	list.buttons[0].GetWidget().Rect = image.Rect(0, 0, 100, 20)
	list.buttons[1].GetWidget().Rect = image.Rect(0, 20, 100, 40)

	entry, ok := list.EntryAt(10, 25)
	is.True(ok)
	is.Equal(entry, "second")

	_, ok = list.EntryAt(10, 50)
	is.True(!ok) // outside the list
}

func TestList_SliderFollowsWhenTheEntriesFit(t *testing.T) {
	is := is.New(t)

	list := newList(t,
		ListOpts.Entries([]interface{}{"first", "second"}),
		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}))
	list.SetLocation(image.Rect(0, 0, 100, 400))
	list.setScrollTop(1) // scrolled to the end while there were more

	render(list, t)

	is.Equal(list.scrollContainer.ScrollTop, 0.0)
	is.Equal(list.vSlider.Current, 0)
}

func TestList_ScrollsFromTheStart(t *testing.T) {
	is := is.New(t)

	entries := make([]interface{}, 100)
	for index := range entries {
		entries[index] = fmt.Sprintf("entry %d", index)
	}
	list := newList(t,
		ListOpts.Entries(entries),
		ListOpts.EntryLabelFunc(func(e interface{}) string {
			result, _ := e.(string)
			return result
		}))
	list.SetLocation(image.Rect(0, 0, 100, 100))
	render(list, t)
	// Focus settled, as a window's input would leave it: the list then
	// stops bringing the focused entry back into view.
	list.prevFocusIndex = list.focusIndex
	screen := ebiten.NewImage(1, 1)

	// The wheel moves the slider at the end of an update; the window draws
	// before the next update, where the slider tells the scroll of it.
	list.scrollContainer.GetWidget().ScrolledEvent.Fire(&WidgetScrolledEventArgs{Y: -3})
	event.ExecuteDeferred()
	moved := list.vSlider.Current
	list.Render(screen)
	list.Update(&UpdateObject{})
	event.ExecuteDeferred()
	list.Render(screen)

	is.Equal(list.vSlider.Current, moved)
	is.True(list.scrollContainer.ScrollTop > 0)
}

func newList(t *testing.T, opts ...ListOpt) *List {
	t.Helper()

	l := NewList(append(opts, []ListOpt{
		ListOpts.ScrollContainerImage(&ScrollContainerImage{
			Idle:     newNineSliceEmpty(t),
			Disabled: newNineSliceEmpty(t),
			Mask:     newNineSliceEmpty(t),
		}),

		ListOpts.SliderParams(&SliderParams{
			TrackImage: &SliderTrackImage{},
			HandleImage: &ButtonImage{
				Idle:    newNineSliceEmpty(t),
				Pressed: newNineSliceEmpty(t),
			}}),

		ListOpts.EntryFontFace(loadFont(t)),

		ListOpts.EntryColor(&ListEntryColor{
			Unselected:                 color.Transparent,
			Selected:                   color.Transparent,
			DisabledUnselected:         color.Transparent,
			DisabledSelected:           color.Transparent,
			SelectedBackground:         color.Transparent,
			DisabledSelectedBackground: color.Transparent,
		}),
	}...)...)

	event.ExecuteDeferred()
	render(l, t)
	return l
}

func listEntryButtons(l *List) []*Button {
	return l.buttons
}

func TestList_HorizontalScroll(t *testing.T) {
	is := is.New(t)
	view := image.Rect(0, 0, 100, 20)
	content := image.Rect(0, 0, 300, 200)

	// An entry wider than the view shows its start, and stays there: before,
	// it was moved to fit one end, then the other, every tick.
	wide := image.Rect(0, 40, 300, 60)
	is.Equal(horizontalScroll(wide, view, content, 0), 0.0)
	scrolled := view.Add(image.Pt(150, 0))
	is.Equal(horizontalScroll(wide, scrolled, content, 0.75), 0.0)

	// One that fits is scrolled until its end is in view.
	narrow := image.Rect(150, 40, 250, 60)
	is.Equal(horizontalScroll(narrow, view, content, 0), 0.75)

	// Content no wider than the view never scrolls.
	is.Equal(horizontalScroll(narrow, view, image.Rect(0, 0, 100, 200), 0.5), 0.0)
}

func TestList_EntryShown(t *testing.T) {
	is := is.New(t)

	view := image.Rect(0, 0, 100, 200)
	is.True(entryShown(image.Rect(0, 10, 100, 30), view, 0, 0))    // inside
	is.True(entryShown(image.Rect(0, 10, 300, 30), view, 0, 0))    // wider than the view, at its start
	is.True(!entryShown(image.Rect(0, 10, 300, 30), view, 0, 0.5)) // wider, scrolled away from its start
	is.True(!entryShown(image.Rect(0, 190, 100, 210), view, 0, 0)) // past the bottom
	is.True(!entryShown(image.Rect(0, -10, 100, 10), view, 0, 0))  // above the top
}
