package puzzle

// Direction represents one of the 8 directions words can be placed in the grid
type Direction int

const (
	Right Direction = iota
	Left
	Down
	Up
	DownRight
	DownLeft
	UpRight
	UpLeft
)

const directionCount = 8

var (
	baseDirections  = [directionCount]Direction{Right, Left, Down, Up, DownRight, DownLeft, UpRight, UpLeft}
	directionDeltas = [directionCount]struct {
		dr int
		dc int
	}{
		{dr: 0, dc: 1},   // Right
		{dr: 0, dc: -1},  // Left
		{dr: 1, dc: 0},   // Down
		{dr: -1, dc: 0},  // Up
		{dr: 1, dc: 1},   // DownRight
		{dr: 1, dc: -1},  // DownLeft
		{dr: -1, dc: 1},  // UpRight
		{dr: -1, dc: -1}, // UpLeft
	}
)

// AllDirections returns all possible directions
func AllDirections() []Direction {
	dirs := make([]Direction, len(baseDirections))
	copy(dirs, baseDirections[:])
	return dirs
}

// Delta returns the row and column delta for moving in this direction
func (d Direction) Delta() (dr, dc int) {
	if d < 0 || int(d) >= len(directionDeltas) {
		return 0, 0
	}
	delta := directionDeltas[d]
	return delta.dr, delta.dc
}

// String returns a human-readable name for the direction
func (d Direction) String() string {
	switch d {
	case Right:
		return "Right"
	case Left:
		return "Left"
	case Down:
		return "Down"
	case Up:
		return "Up"
	case DownRight:
		return "DownRight"
	case DownLeft:
		return "DownLeft"
	case UpRight:
		return "UpRight"
	case UpLeft:
		return "UpLeft"
	default:
		return "Unknown"
	}
}
