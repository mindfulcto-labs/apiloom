package identity

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateMFAPolicy(t *testing.T) {
	tests := []struct {
		policy  string
		wantErr bool
	}{
		{"disabled", false},
		{"optional", false},
		{"required_for_admins", false},
		{"required_for_all", false},
		{"invalid", true},
		{"", true},
		{"REQUIRED_FOR_ALL", true}, // case-sensitive
	}

	for _, tt := range tests {
		t.Run(tt.policy, func(t *testing.T) {
			err := ValidateMFAPolicy(tt.policy)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRequireMFA(t *testing.T) {
	mfaVerified := map[string]any{"mfa_verified": true}
	noMFA := map[string]any{}
	nilClaims := map[string]any(nil)

	tests := []struct {
		name    string
		policy  MFAPolicy
		role    string
		claims  map[string]any
		wantErr error
	}{
		// Disabled: always OK.
		{"disabled allows anyone", MFAPolicyDisabled, "developer", noMFA, nil},
		{"disabled allows admin without MFA", MFAPolicyDisabled, "org_admin", noMFA, nil},

		// Optional: always OK.
		{"optional allows developer without MFA", MFAPolicyOptional, "developer", noMFA, nil},
		{"optional allows admin without MFA", MFAPolicyOptional, "org_admin", noMFA, nil},

		// Required for admins: blocks admins without MFA, allows developers.
		{"required_for_admins blocks org_admin without MFA", MFAPolicyRequiredForAdmins, "org_admin", noMFA, ErrMFARequired},
		{"required_for_admins blocks platform_admin without MFA", MFAPolicyRequiredForAdmins, "platform_admin", noMFA, ErrMFARequired},
		{"required_for_admins allows org_admin with MFA", MFAPolicyRequiredForAdmins, "org_admin", mfaVerified, nil},
		{"required_for_admins allows developer without MFA", MFAPolicyRequiredForAdmins, "developer", noMFA, nil},
		{"required_for_admins allows viewer without MFA", MFAPolicyRequiredForAdmins, "viewer", noMFA, nil},

		// Required for all: blocks everyone without MFA.
		{"required_for_all blocks developer without MFA", MFAPolicyRequiredForAll, "developer", noMFA, ErrMFARequired},
		{"required_for_all blocks admin without MFA", MFAPolicyRequiredForAll, "org_admin", noMFA, ErrMFARequired},
		{"required_for_all allows developer with MFA", MFAPolicyRequiredForAll, "developer", mfaVerified, nil},
		{"required_for_all allows admin with MFA", MFAPolicyRequiredForAll, "org_admin", mfaVerified, nil},
		{"required_for_all blocks with nil claims", MFAPolicyRequiredForAll, "developer", nilClaims, ErrMFARequired},

		// Edge: mfa_verified is not a bool.
		{"mfa_verified string is not accepted", MFAPolicyRequiredForAll, "developer", map[string]any{"mfa_verified": "true"}, ErrMFARequired},
		{"mfa_verified false is not accepted", MFAPolicyRequiredForAll, "developer", map[string]any{"mfa_verified": false}, ErrMFARequired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RequireMFA(tt.policy, tt.role, tt.claims)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestIsAdminRole(t *testing.T) {
	assert.True(t, isAdminRole("org_admin"))
	assert.True(t, isAdminRole("platform_admin"))
	assert.False(t, isAdminRole("developer"))
	assert.False(t, isAdminRole("viewer"))
}
