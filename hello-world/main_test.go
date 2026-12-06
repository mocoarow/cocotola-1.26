package main_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	main "github.com/mocoarow/cocotola-1.26/hello-world"
)

func Test_Message_shouldReturnHelloWorld(t *testing.T) {
	t.Parallel()

	// given
	expected := "Hello World"

	// when
	got := main.Message()

	// then
	assert.Equal(t, expected, got)
}
