package grs

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSourceGraph(t *testing.T) {
	value, err := NewSourceGraph(42).Run()
	assert.NoError(t, err)
	assert.Equal(t, 42, value)

	value, err = NewSourceGraph(func() (int, error) { return 42, nil }).Run()
	assert.NoError(t, err)
	assert.Equal(t, 42, value)

	value, err = NewSourceGraph(func() (int, error) { return 0, errors.New("test error") }).Run()
	assert.Error(t, err)

	value, err = NewSourceGraph(func() int { return 42 }).Run()
	assert.NoError(t, err)
	assert.Equal(t, 42, value)

	value, err = NewSourceGraph(func(i int) int { return i }).Run()
	assert.Error(t, err)
}
