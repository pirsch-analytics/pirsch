package metrics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRequired(t *testing.T) {
	assert.Equal(t, Visitors{}, Required(CR{}))
	assert.Equal(t, Visitors{}, Required(RelativeVisitors{}))
	assert.Equal(t, Bounces{}, Required(BounceRate{}))
	assert.Equal(t, Entries{}, Required(EntryRate{}))
	assert.Equal(t, Exits{}, Required(ExitRate{}))
	assert.Equal(t, PageViews{}, Required(RelativeViews{}))
	assert.Nil(t, Required(Visitors{}))
}
