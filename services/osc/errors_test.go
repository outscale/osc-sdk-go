package osc_test

import (
	"encoding/json"
	"testing"

	"github.com/outscale/osc-sdk-go/services/osc/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestError(t *testing.T) {
	payload := `{
  "Errors": [
    {
      "Code": "4105",
      "Details": "The provided value 'vpc-foo' is malformed.",
      "Type": "InvalidParameterValue"
    }
  ],
  "ResponseContext": {
    "RequestId": "437390f6-7673-4a50-9fa5-3968284404f7"
  }
}`
	var resp osc.ErrorResponse
	err := json.Unmarshal([]byte(payload), &resp)
	require.NoError(t, err)
	assert.Equal(t,
		"4105/InvalidParameterValue: The provided value 'vpc-foo' is malformed.",
		resp.Error())
}
