package ui

import "github.com/nsgo-dev/nsgo/core"

// StyleBuilder builds a core.Style in chained calls. Each method returns
// a new builder, so a builder stays reusable. Its zero value is empty;
// With merges any core.Style field the builder does not name.
type StyleBuilder struct{ style core.Style }

// NewStyle returns an empty StyleBuilder.
func NewStyle() StyleBuilder { return StyleBuilder{} }

// With merges s into the builder; fields s sets replace theirs.
func (b StyleBuilder) With(s core.Style) StyleBuilder {
	b.style = b.style.Merge(s)
	return b
}

// Grow sets how much of the free space the box takes along its parent's
// main axis.
func (b StyleBuilder) Grow(factor float32) StyleBuilder {
	b.style.FlexGrow = factor
	return b
}

// Shrink sets how much the box shrinks when its parent is too small.
func (b StyleBuilder) Shrink(factor float32) StyleBuilder {
	b.style.FlexShrink = core.Shrink(factor)
	return b
}

// Gap sets the space between children.
func (b StyleBuilder) Gap(points core.Points) StyleBuilder {
	b.style.Gap = points
	return b
}

// RowGap sets the space between rows of wrapped children.
func (b StyleBuilder) RowGap(points core.Points) StyleBuilder {
	b.style.RowGap = points
	return b
}

// ColumnGap sets the space between columns of wrapped children.
func (b StyleBuilder) ColumnGap(points core.Points) StyleBuilder {
	b.style.ColumnGap = points
	return b
}

// Padding sets the space inside the box.
func (b StyleBuilder) Padding(edges core.Edges) StyleBuilder {
	b.style.Padding = edges
	return b
}

// Margin sets the space outside the box.
func (b StyleBuilder) Margin(edges core.Edges) StyleBuilder {
	b.style.Margin = edges
	return b
}

// Width sets the box's width.
func (b StyleBuilder) Width(length core.Length) StyleBuilder {
	b.style.Width = length
	return b
}

// Height sets the box's height.
func (b StyleBuilder) Height(length core.Length) StyleBuilder {
	b.style.Height = length
	return b
}

// MinWidth sets the box's minimum width.
func (b StyleBuilder) MinWidth(length core.Length) StyleBuilder {
	b.style.MinWidth = length
	return b
}

// MinHeight sets the box's minimum height.
func (b StyleBuilder) MinHeight(length core.Length) StyleBuilder {
	b.style.MinHeight = length
	return b
}

// MaxWidth sets the box's maximum width.
func (b StyleBuilder) MaxWidth(length core.Length) StyleBuilder {
	b.style.MaxWidth = length
	return b
}

// MaxHeight sets the box's maximum height.
func (b StyleBuilder) MaxHeight(length core.Length) StyleBuilder {
	b.style.MaxHeight = length
	return b
}

// AlignItems sets how children align on the cross axis.
func (b StyleBuilder) AlignItems(align core.Align) StyleBuilder {
	b.style.AlignItems = align
	return b
}

// AlignSelf sets how the box aligns itself on its parent's cross axis.
func (b StyleBuilder) AlignSelf(align core.Align) StyleBuilder {
	b.style.AlignSelf = align
	return b
}

// JustifyContent sets how children spread along the main axis.
func (b StyleBuilder) JustifyContent(justify core.Justify) StyleBuilder {
	b.style.JustifyContent = justify
	return b
}

// Background sets the box's background color.
func (b StyleBuilder) Background(color core.Color) StyleBuilder {
	b.style.Background = color
	return b
}

// CornerRadius sets the radius of every corner.
func (b StyleBuilder) CornerRadius(points core.Points) StyleBuilder {
	b.style.CornerRadius = points
	return b
}

// BorderWidth sets the width of the border on every side.
func (b StyleBuilder) BorderWidth(points core.Points) StyleBuilder {
	b.style.BorderWidth = points
	return b
}

// BorderColor sets the border's color.
func (b StyleBuilder) BorderColor(color core.Color) StyleBuilder {
	b.style.BorderColor = color
	return b
}

// Style returns the built style.
func (b StyleBuilder) Style() core.Style { return b.style }
