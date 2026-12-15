package helper

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

var ErrorMessageTesting = fmt.Errorf("test error")

func AssertValidityCondition(t *testing.T, result any, err error, isValidTesting bool) {
	t.Helper()
	if isValidTesting {
		assert.NotNil(t, result)
		assert.NoError(t, err)
		return
	}
	assert.Nil(t, result)
	assert.Error(t, err)
}
