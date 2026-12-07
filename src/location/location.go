package location

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/wthys/goaoc/util"
)

var (
	reFromStr      = regexp.MustCompile("^\\s*[(]\\s*(-?\\d+)\\s*,\\s*(-?\\d+)\\s*[)]\\s*$")
	reFromStr3     = regexp.MustCompile("^\\s*[(]\\s*(-?\\d+)\\s*,\\s*(-?\\d+)\\s*,\\s*(-?\\d+)\\s*[)]\\s*$")
	ErrWrongFormat = fmt.Errorf("wrong Location format")
)

// New creates a new Location with the given coordinates
func New(x, y int) Location {
	return Location{x, y}
}

// New3 creates a new Location3 with the given coordinates
func New3(x, y, z int) Location3 {
	return Location3{x, y, z}
}

// FromString parses a string into a Location. The string should be formatted as '(x, y)' with x and y integers. Returns a Location and an error, when error is not nil, Location must be ignored.
func FromString(input string) (Location, error) {
	none := Location{}
	caps := reFromStr.FindStringSubmatch(input)
	if caps == nil {
		return none, ErrWrongFormat
	}

	var (
		err  error = nil
		x, y int
	)

	x, err = strconv.Atoi(caps[1])
	if err != nil {
		return none, err
	}
	y, err = strconv.Atoi(caps[2])
	if err != nil {
		return none, err
	}

	return New(x, y), nil
}

// FromString3 parses a string into a Location3. The string must be formated as '(x, y, z)' with x, y and z integers. Returns a Location3 and an error, when error is not nil Location3 must be ignored.
func FromString3(input string) (Location3, error) {
	none := Location3{}
	caps := reFromStr3.FindStringSubmatch(input)
	if caps == nil {
		return none, ErrWrongFormat
	}

	var (
		err     error = nil
		x, y, z int
	)

	x, err = strconv.Atoi(caps[1])
	if err != nil {
		return none, err
	}

	y, err = strconv.Atoi(caps[2])
	if err != nil {
		return none, err
	}

	z, err = strconv.Atoi(caps[3])
	if err != nil {
		return none, err
	}

	return New3(x, y, z), nil
}

type (
	// Location is a 2D coordinate with integer values in x and y
	Location struct {
		X, Y int
	}

	// Location3 is a 3D coordinate with integer values in x, y and z
	Location3 struct {
		X, Y, Z int
	}

	// Locations is a slice of Location
	Locations []Location

	// Locations3 is a slice of Location3
	Locations3 []Location3
)

// String returns a string representation of a Location, parseable by FromString.
func (l Location) String() string {
	return fmt.Sprintf("(%d,%d)", l.X, l.Y)
}

// Add returns a new Location that is the piece-wise sum of this and the other Location coordinates.
func (l Location) Add(o Location) Location {
	return New(l.X+o.X, l.Y+o.Y)
}

// Scale returns a new Location with this ones' coordinates scaled by the given scale.
func (l Location) Scale(scale int) Location {
	return New(l.X*scale, l.Y*scale)
}

// Subtract returns a new Location with the others coordinates subtracted.
func (l Location) Subtract(o Location) Location {
	return New(l.X-o.X, l.Y-o.Y)
}

// Unit returns a new Location with the signs of each respective coordinate of the original.
func (l Location) Unit() Location {
	return New(util.Sign(l.X), util.Sign(l.Y))
}

// Manhattan calculates the Manhattan magnitude for this Location. Essentially sums the absolute values of this Location.
func (l Location) Manhattan() int {
	return util.Abs(l.X) + util.Abs(l.Y)
}

// Magnitude calculates the Euler magnitude for this Location.
func (l Location) Magnitude() float64 {
	return math.Sqrt(float64(l.X*l.X + l.Y*l.Y))
}

// Abs returns a new Location with the absolute values of this Location's coordinates.
func (l Location) Abs() Location {
	return New(util.Abs(l.X), util.Abs(l.Y))
}

// String returns a string representation of this Location3, parsable by FromString3.
func (l Location3) String() string {
	return fmt.Sprintf("(%d,%d,%d)", l.X, l.Y, l.Z)
}

// Add returns a new Location3 with the piece-wise sum of this and the others coordinates.
func (l Location3) Add(o Location3) Location3 {
	return New3(l.X+o.X, l.Y+o.Y, l.Z+o.Z)
}

// Scale returns a new Location3 with this Location3's coordinates scaled by the given coordinate.
func (l Location3) Scale(scale int) Location3 {
	return New3(l.X*scale, l.Y*scale, l.Z*scale)
}

// Subtract returns a new Location3 that has the other Location3's coordinates subtracted from this Location3.
func (l Location3) Subtract(o Location3) Location3 {
	return New3(l.X-o.X, l.Y-o.Y, l.Z-o.Z)
}

// Unit returns a Location3 that contains the sign of each of this Location3's coordinates.
func (l Location3) Unit() Location3 {
	return New3(util.Sign(l.X), util.Sign(l.Y), util.Sign(l.Z))
}

// Manhattan returns the Manhattan magnitude of this Location3. Essentially the sum of the absolute coordinate values.
func (l Location3) Manhattan() int {
	return util.Abs(l.X) + util.Abs(l.Y) + util.Abs(l.Z)
}

// Magnitude returns the Euler magnitude of this Location3.
func (l Location3) Magnitude() float64 {
	return math.Sqrt(float64(l.X*l.X + l.Y*l.Y + l.Z*l.Z))
}

// Abs returns a Location3 that has the absolute values for this Location3's coordinates.
func (l Location3) Abs() Location3 {
	return New3(util.Abs(l.X), util.Abs(l.Y), util.Abs(l.Z))
}

// Neejbers returns the 8 grid neighbours of this Location as Locations.
func (l Location) Neejbers() Locations {
	xl := l.X - 1
	xm := l.X
	xr := l.X + 1
	yt := l.Y - 1
	ym := l.Y
	yb := l.Y + 1
	return []Location{
		New(xl, yt), New(xm, yt), New(xr, yt),
		New(xl, ym), New(xr, ym),
		New(xl, yb), New(xm, yb), New(xr, yb),
	}
}

// OrthoNeejbers returns the 4 orthogonal neighbours of this Location as Locations.
func (l Location) OrthoNeejbers() Locations {
	xl := l.X - 1
	xm := l.X
	xr := l.X + 1
	yt := l.Y - 1
	ym := l.Y
	yb := l.Y + 1
	return []Location{
		New(xm, yt), New(xr, ym), New(xm, yb), New(xl, ym),
	}
}

// Rotate90 rotates the Location 90 degrees around the origin n times.
func (l Location) Rotate90(n int) Location {
	n = (n%4 + 4) % 4 // make sure we have 0, 1, 2 or 3
	rot := l.Add(New(0, 0))
	for r := 0; r < n; r++ {
		rot = New(rot.Y, -rot.X)
	}
	return rot
}

// Midpoint returns the midpoint between the Location and the other Location.
func (l Location) Midpoint(o Location) Location {
	s := l.Add(o)
	return New(s.X/2, s.Y/2)
}
