package controlplane

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// TestAgentStore_UnitValidation tests the agent domain model validation
// that the store relies on. Integration tests with real Postgres are in
// the integration test suite.
func TestAgentStore_UnitValidation(t *testing.T) {
	t.Run("UpdateAgentRequest JSON roundtrip", func(t *testing.T) {
		name := "updated-name"
		desc := "updated description"
		trust := domain.TrustElevated
		req := UpdateAgentRequest{
			Name:         &name,
			Description:  &desc,
			Capabilities: []string{"tool_call", "config_change"},
			TrustLevel:   &trust,
			Metadata:     json.RawMessage(`{"key":"value"}`),
		}

		data, err := json.Marshal(req)
		require.NoError(t, err)

		var decoded UpdateAgentRequest
		require.NoError(t, json.Unmarshal(data, &decoded))

		assert.Equal(t, *req.Name, *decoded.Name)
		assert.Equal(t, *req.Description, *decoded.Description)
		assert.Equal(t, req.Capabilities, decoded.Capabilities)
		assert.Equal(t, *req.TrustLevel, *decoded.TrustLevel)
		assert.JSONEq(t, `{"key":"value"}`, string(decoded.Metadata))
	})

	t.Run("AgentListFilter with status", func(t *testing.T) {
		status := domain.AgentActive
		f := AgentListFilter{
			OrgID:  uuid.New(),
			Status: &status,
		}
		assert.Equal(t, domain.AgentActive, *f.Status)
	})

	t.Run("AgentListFilter without status", func(t *testing.T) {
		f := AgentListFilter{
			OrgID: uuid.New(),
		}
		assert.Nil(t, f.Status)
	})
}
