package image

import (
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

func TestNineSlice_MinSize(t *testing.T) {
	is := is.New(t)

	n := NewNineSlice(newImageEmptySize(20, 20, t), [3]int{3, 10, 7}, [3]int{2, 16, 2})
	w, h := n.MinSize()
	is.Equal(w, 10)
	is.Equal(h, 4)

	n = NewNineSliceColor(color.White)
	w, h = n.MinSize()
	is.Equal(w, 0)
	is.Equal(h, 0)

	n = NewNineSliceColor(color.Transparent)
	w, h = n.MinSize()
	is.Equal(w, 0)
	is.Equal(h, 0)
}

func newImageEmptySize(width int, height int, t *testing.T) *ebiten.Image {
	t.Helper()
	return ebiten.NewImage(width, height)
}

func Test_NewNineSliceColor(t *testing.T) {
	is := is.New(t)

	n := NewNineSliceColor(nil)
	is.Equal(n.transparent, true)

	n = NewNineSliceColor(color.RGBA{0, 0, 0, 0})
	is.Equal(n.transparent, true)
}

func Test_NewNineSliceBorder(t *testing.T) {
    is := is.New(t)

    img := newImageEmptySize(20, 20, t)
    n := NewNineSliceBorder(img, 3)

    is.Equal(n.widths[0], 3)
    is.Equal(n.widths[1], 20 - 3 * 2)
    is.Equal(n.widths[2], 3)
    is.Equal(n.heights[0], 3)
    is.Equal(n.heights[1], 20 - 3 * 2)
    is.Equal(n.heights[2], 3)
}

// changingColor is a color whose value can change, as one read from a theme.
type changingColor struct{ value color.Color }

func (c *changingColor) RGBA() (uint32, uint32, uint32, uint32) { return c.value.RGBA() }

func TestNineSlice_ColorsReadWhenDrawn(t *testing.T) {
	is := is.New(t)

	c := &changingColor{value: color.White}
	n := NewNineSliceColor(c)
	is.True(n.colors != nil)              // drawn from its color, not an image
	is.Equal(n.colors[4], color.Color(c)) // the color itself, read when drawn
	w, h := n.MinSize()
	is.Equal(w, 0)
	is.Equal(h, 0)

	bordered := NewBorderedNineSliceColor(c, color.Black, 2)
	is.Equal(bordered.colors[4], color.Color(c))           // body
	is.Equal(bordered.colors[0], color.Color(color.Black)) // border
	w, h = bordered.MinSize()
	is.Equal(w, 4)
	is.Equal(h, 4)

	screen := ebiten.NewImage(20, 20)
	n.Draw(screen, 20, 20, nil)
	c.value = color.Black
	bordered.Draw(screen, 20, 20, func(opts *ebiten.DrawImageOptions) { opts.GeoM.Translate(1, 1) })
}
