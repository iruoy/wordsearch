package puzzle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllDirections(t *testing.T) {
	dirs := AllDirections()
	assert.Len(t, dirs, 8)
}

func TestDirection_Delta(t *testing.T) {
	tests := []struct {
		dir Direction
		dr  int
		dc  int
	}{
		{Right, 0, 1},
		{Left, 0, -1},
		{Down, 1, 0},
		{Up, -1, 0},
		{DownRight, 1, 1},
		{DownLeft, 1, -1},
		{UpRight, -1, 1},
		{UpLeft, -1, -1},
		{Direction(99), 0, 0},
	}

	for _, tt := range tests {
		dr, dc := tt.dir.Delta()
		assert.Equal(t, tt.dr, dr)
		assert.Equal(t, tt.dc, dc)
	}
}

func TestDirection_String(t *testing.T) {
	assert.Equal(t, "Right", Right.String())
	assert.Equal(t, "Left", Left.String())
	assert.Equal(t, "Down", Down.String())
	assert.Equal(t, "Up", Up.String())
	assert.Equal(t, "DownRight", DownRight.String())
	assert.Equal(t, "DownLeft", DownLeft.String())
	assert.Equal(t, "UpRight", UpRight.String())
	assert.Equal(t, "UpLeft", UpLeft.String())
	assert.Equal(t, "Unknown", Direction(99).String())
}
