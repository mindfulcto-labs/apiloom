// Package authz provides per-request authorization for the Apiloom control plane.
// The Authorizer interface is implemented by StubAuthorizer (always-allow for
// authenticated members, no RBAC) and OpenFGAAuthorizer (production, OpenFGA Check).
// Authorization is checked on every mutation — no session caching.
package authz
