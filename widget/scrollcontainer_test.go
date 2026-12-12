package widget

import (
	"image"
	"testing"

	"github.com/matryer/is"
)

func TestScrollContainer_ContentThatFitsIsNotScrolled(t *testing.T) {
	is := is.New(t)

	content := NewContainer(ContainerOpts.WidgetOpts(WidgetOpts.MinSize(50, 20)))
	scroll := NewScrollContainer(
		ScrollContainerOpts.Image(&ScrollContainerImage{
			Idle:     newNineSliceEmpty(t),
			Disabled: newNineSliceEmpty(t),
			Mask:     newNineSliceEmpty(t),
		}),
		ScrollContainerOpts.Content(content),
	)
	scroll.Validate()
	scroll.SetLocation(image.Rect(0, 0, 100, 100))
	// Scrolled to the end while the content was taller than the view.
	scroll.ScrollTop, scroll.ScrollLeft = 1, 1

	render(scroll, t)

	is.Equal(content.GetWidget().Rect.Min, image.Pt(0, 0)) // no gap before it
	is.Equal(scroll.ScrollTop, 0.0)
	is.Equal(scroll.ScrollLeft, 0.0)
}
