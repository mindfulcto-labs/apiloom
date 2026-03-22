package identity

import (
	"errors"
	"fmt"
	"strings"
)

// MFAPolicy defines the MFA enforcement level for an organization.
type MFAPolicy string

const (
	// MFAPolicyDisabled means MFA is not enforced.
	MFAPolicyDisabled MFAPolicy = "disabled"
	// MFAPolicyOptional means MFA is available but not enforced.
	MFAPolicyOptional MFAPolicy = "optional"
	// MFAPolicyRequiredForAdmins means MFA is enforced for admin roles only.
	MFAPolicyRequiredForAdmins MFAPolicy = "required_for_admins"
	// MFAPolicyRequiredForAll means MFA is enforced for all users.
	MFAPolicyRequiredForAll MFAPolicy = "required_for_all"
)

// ErrMFARequired is returned when a session lacks MFA verification but the policy requires it.
var ErrMFARequired = errors.New("MFA verification required")

// validMFAPolicies enumerates the allowed MFA policy values.
var validMFAPolicies = map[MFAPolicy]bool{
	MFAPolicyDisabled:          true,
	MFAPolicyOptional:          true,
	MFAPolicyRequiredForAdmins: true,
	MFAPolicyRequiredForAll:    true,
}

// ValidateMFAPolicy returns an error if the policy is not a recognized value.
func ValidateMFAPolicy(policy string) error {
	if !validMFAPolicies[MFAPolicy(policy)] {
		return fmt.Errorf("invalid MFA policy %q: must be one of disabled, optional, required_for_admins, required_for_all", policy)
	}
	return nil
}

// isAdminRole returns true if the role is a privileged role that should be
// subject to admin-level MFA enforcement.
func isAdminRole(role string) bool {
	r := strings.ToLower(role)
	return r == "platform_admin" || r == "org_admin"
}

// RequireMFA checks whether the session meets the org's MFA policy.
// sessionClaims should contain "mfa_verified": true if MFA was completed.
// userRole is the user's role in the org (e.g., "org_admin", "developer").
//
// Returns ErrMFARequired if the policy requires MFA but the session lacks verification.
// Returns nil if MFA is not required or the session is verified.
func RequireMFA(policy MFAPolicy, userRole string, sessionClaims map[string]any) error {
	switch policy {
	case MFAPolicyDisabled, MFAPolicyOptional:
		return nil

	case MFAPolicyRequiredForAdmins:
		if !isAdminRole(userRole) {
			return nil
		}
		if isMFAVerified(sessionClaims) {
			return nil
		}
		return ErrMFARequired

	case MFAPolicyRequiredForAll:
		if isMFAVerified(sessionClaims) {
			return nil
		}
		return ErrMFARequired

	default:
		return fmt.Errorf("unknown MFA policy: %q", policy)
	}
}

// isMFAVerified checks if the session claims contain a truthy mfa_verified claim.
func isMFAVerified(claims map[string]any) bool {
	if claims == nil {
		return false
	}
	v, ok := claims["mfa_verified"]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}
