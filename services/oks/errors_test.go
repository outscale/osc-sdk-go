package oks_test

import (
	"encoding/json"
	"testing"

	"github.com/outscale/osc-sdk-go/services/oks/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestError(t *testing.T) {
	payload := `{
  "Errors": [
    {
      "Code": "422",
      "Details": [
        {
          "type": "string_pattern_mismatch",
          "loc": [
            "body",
            "name"
          ],
          "msg": "String should match pattern '^[a-z][a-z0-9-]*[a-z0-9]$'",
          "input": "foo+",
          "ctx": {
            "pattern": "^[a-z][a-z0-9-]*[a-z0-9]$"
          }
        }
      ],
      "Type": "ValidationError"
    }
  ],
  "ResponseContext": {
    "RequestId": "f0116b3a-bddc-4cfc-8565-601252651449"
  }
}`
	var resp oks.ErrorResponse
	err := json.Unmarshal([]byte(payload), &resp)
	require.NoError(t, err)
	assert.Equal(t,
		"422/ValidationError: string_pattern_mismatch in body/name (String should match pattern '^[a-z][a-z0-9-]*[a-z0-9]$')",
		resp.Error())
}
