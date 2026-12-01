package sdk_test

import (
	"encoding/json"
	"testing"

	buildkite "github.com/buildkite/buildkite-sdk/sdk/go/sdk/buildkite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandStepConcurrencyUnmarshal(t *testing.T) {
	t.Run("Int", func(t *testing.T) {
		var step buildkite.CommandStep
		require.NoError(t, json.Unmarshal([]byte(`{"concurrency":1}`), &step))
		require.NotNil(t, step.Concurrency)
		require.NotNil(t, step.Concurrency.Int)
		assert.Equal(t, 1, *step.Concurrency.Int)
		assert.Nil(t, step.Concurrency.CommandStepConcurrency)
		CheckResult(t, step, `{"concurrency":1}`)
	})

	t.Run("Object", func(t *testing.T) {
		var step buildkite.CommandStep
		require.NoError(t, json.Unmarshal([]byte(`{"concurrency":{"limit":1,"group":"deploy"}}`), &step))
		require.NotNil(t, step.Concurrency)
		require.NotNil(t, step.Concurrency.CommandStepConcurrency)
		assert.Nil(t, step.Concurrency.Int)
		assert.Equal(t, "deploy", (*step.Concurrency.CommandStepConcurrency)["group"])
		CheckResult(t, step, `{"concurrency":{"group":"deploy","limit":1}}`)
	})

	t.Run("Null", func(t *testing.T) {
		var step buildkite.CommandStep
		require.NoError(t, json.Unmarshal([]byte(`{"concurrency":null}`), &step))
		assert.Nil(t, step.Concurrency)

		var concurrency buildkite.CommandStepConcurrency
		require.NoError(t, json.Unmarshal([]byte(`null`), &concurrency))
		assert.Nil(t, concurrency.Int)
		assert.Nil(t, concurrency.CommandStepConcurrency)
	})

	t.Run("Invalid", func(t *testing.T) {
		var step buildkite.CommandStep
		assert.Error(t, json.Unmarshal([]byte(`{"concurrency":"1"}`), &step))
		assert.Error(t, json.Unmarshal([]byte(`{"concurrency":1.5}`), &step))
		assert.Error(t, json.Unmarshal([]byte(`{"concurrency":true}`), &step))
	})
}
