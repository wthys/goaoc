package grid

import (
	L "github.com/wthys/goaoc/location"
	I "github.com/wthys/goaoc/util/interval"
)

type (
	// Bounds provids a way to bound a collection of Location.
	Bounds interface {
		// Has check if the given Location is inside the Bounds
		Has(L.Location) bool
		// Width gives the absolute width of the Bounds. This is the absolute difference between X coordinates of all accommodated Locations.
		Width() int
		// Height gives the absolute height of the Bounds. This is the absolute differences between the Y coordinates of all accommodated Locations.
		Height() int
		// If there were any accomodated Locations.
		IsEmpty() bool

		// TopLeft returns the top left Location of the Bounds. Not necessarily a valid Location but there won't be any Locations that have a lower X or Y.
		TopLeft() L.Location
		// TopRight returns the top right Location of the Bounds. Not necessarily a valid Location but there won't be any Locations that have a greater X or lower Y.
		TopRight() L.Location
		// BottomLeft returns the bottom left Location of the Bounds. Not necessarily a valid Location but there won't be any Locations that have a lower X or greater Y.
		BottomLeft() L.Location
		// BottomRight returns the bottom right Location of the Bounds. Not necessarily a valid Location but there won't be any Locations that have a greater X or Y.
		BottomRight() L.Location

		// Intersects check if another Bounds has an overlap with this Bounds.
		Intersects(Bounds) bool
		// Accommodate possibly expands the Bounds to include the new Location. The returned Bounds is adjusted so that the new Location returns true on a Has(Location) call.
		Accomodate(L.Location) Bounds
		// ForEach iterates over all possible Locations in the Bounds, even if they haven't been explicitly accomodated for. Be mindful when using this, it may add a lot of additional elements for sparse accommodated coordinates.
		ForEach(func(L.Location))
	}

	bounds struct {
		X, Y I.Interval
	}
)

// Has checks if the Location fits within Bounds, i.e. it is not stricyly outside of it.
func (b bounds) Has(loc L.Location) bool {
	return b.X.Contains(loc.X) && b.Y.Contains(loc.Y)
}

// Width returns the size of the X interval.
func (b bounds) Width() int {
	return b.X.Len()
}

// Height returns the size of the Y interval
func (b bounds) Height() int {
	return b.Y.Len()
}

// IsEmpty returns true when any dimension has no possible values.
func (b bounds) IsEmpty() bool {
	return b.X.IsEmpty() || b.Y.IsEmpty()
}

// Accommodate returns a new Bounds that includes the new Location. After calling this, Has(loc) will return true on the result.
func (b bounds) Accomodate(loc L.Location) Bounds {
	if b.IsEmpty() {
		return BoundsFromLocation(loc)
	}

	return bounds{
		I.New(min(b.X.Lower(), loc.X), max(b.X.Upper(), loc.X)),
		I.New(min(b.Y.Lower(), loc.Y), max(b.Y.Upper(), loc.Y)),
	}
}

// TopLeft returns the top left Location in the Bounds. There is no Location that has lower X or Y.
func (b bounds) TopLeft() L.Location {
	return L.New(b.X.Lower(), b.Y.Lower())
}

// TopRight returns the top right Location in the Bounds. There is no Location that has higher X or lower Y.
func (b bounds) TopRight() L.Location {
	return L.New(b.X.Upper(), b.Y.Lower())
}

// BottomLeft returns the bottom left Location in the Bounds. There is no Location that has a lower X or higher Y.
func (b bounds) BottomLeft() L.Location {
	return L.New(b.X.Lower(), b.Y.Upper())
}

// BottomRight returns the bottom right Location in the Bounds. There is no Location that has a higher X or Y.
func (b bounds) BottomRight() L.Location {
	return L.New(b.X.Upper(), b.Y.Upper())
}

// Intersects checks if the other Bounds has an overlap with this Bounds.
func (b bounds) Intersects(o Bounds) bool {
	ob, ok := o.(bounds)
	if !ok {
		tl := o.TopLeft()
		br := o.BottomRight()
		ob = bounds{I.New(tl.X, br.X), I.New(tl.Y, br.Y)}
	}
	return b.X.Intersects(ob.X) && b.Y.Intersects(ob.Y)
}

// BoundsFromLocation gives an initial Bounds based on a single Location.
func BoundsFromLocation(loc L.Location) Bounds {
	return bounds{I.New(loc.X, loc.X), I.New(loc.Y, loc.Y)}
}

// BoundsFromSlice gives an initial Bounds based on a slice of Locations. Equivalent for calling Accomodate consecutively for all values of the input.
func BoundsFromSlice(locations L.Locations) Bounds {
	if len(locations) == 0 {
		return BoundsEmpty()
	}
	b := BoundsFromLocation(locations[0])
	for _, loc := range locations {
		b = b.Accomodate(loc)
	}
	return b
}

// BoundsFromLocations gives an initial Bounds based on Locations. Equivalent for calling Accomodate consecutively for all values in the input.
func BoundsFromLocations(locs ...L.Location) Bounds {
	return BoundsFromSlice(locs)
}

// BoundsEmpty returns an empty Bounds that contains no Locations.
func BoundsEmpty() Bounds {
	return bounds{I.Empty(), I.Empty()}
}

func boundsFromLimits(xmin, xmax, ymin, ymax int) Bounds {
	return bounds{I.New(xmin, xmax), I.New(ymin, ymax)}
}

// ForEach iterates over all possible Locations in the Bounds, regardless of their existence in the original dataset. Iteration happens row by row, meaning all X values are presented before the Y value is increased.
func (b bounds) ForEach(forEach func(loc L.Location)) {
	for y := b.Y.Lower(); y <= b.Y.Upper(); y++ {
		for x := b.X.Lower(); x <= b.X.Upper(); x++ {
			loc := L.New(x, y)
			forEach(loc)
		}
	}
}
