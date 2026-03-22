---
phase: v03-04-gitops
plan: 02
subsystem: infra
tags: [kubernetes, crd, terraform, iac, k8s-operator]

requires:
  - phase: v03-04-gitops-01
    provides: "Declarative config types (RouteManifest, BackendManifest)"
provides:
  - "K8s CRD YAML definitions for FlexRoute, FlexConsumer, FlexPlugin"
  - "Go CRD types in flexgateway.io/v1alpha1 group"
  - "Terraform provider scaffold with 3 resource types and CRUD stubs"
affects: [v03-04-gitops-03, k8s-operator, terraform-provider]

tech-stack:
  added: [k8s.io/apimachinery, k8s.io/apiextensions-apiserver, sigs.k8s.io/yaml, hashicorp/terraform-plugin-sdk/v2]
  patterns: [hand-written CRDs with openAPIV3Schema, terraform provider scaffold with stub CRUD]

key-files:
  created:
    - internal/k8s/crds/types.go
    - internal/k8s/crds/types_test.go
    - internal/k8s/crds/flexroute.yaml
    - internal/k8s/crds/flexconsumer.yaml
    - internal/k8s/crds/flexplugin.yaml
    - internal/terraform/provider.go
    - internal/terraform/resources.go
    - internal/terraform/resources_test.go
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "Hand-written CRDs (no controller-gen or kubebuilder dependency) for minimal footprint"
  - "x-kubernetes-preserve-unknown-fields for config/metadata allowing arbitrary JSON"
  - "Terraform CRUD stubs return fmt.Errorf not-implemented for explicit wiring later"

patterns-established:
  - "CRD YAML + Go types co-located in internal/k8s/crds/ package"
  - "Terraform resources mirror declarative manifest field structure"

requirements-completed: [GIT-4.3, GIT-4.5]

duration: 4min
completed: 2026-03-22
---

# Phase v03-04 Plan 02: CRDs & Terraform Summary

**K8s CRDs for FlexRoute/FlexConsumer/FlexPlugin in flexgateway.io/v1alpha1 and Terraform provider scaffold with 3 resource types**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-22T09:22:23Z
- **Completed:** 2026-03-22T09:26:00Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- Three CRD YAML files (FlexRoute, FlexConsumer, FlexPlugin) with openAPIV3Schema validation
- Go types with proper metav1.TypeMeta/ObjectMeta in flexgateway.io/v1alpha1 group
- Terraform provider with api_url/org_id/api_key config and 3 registered resources
- All CRUD stubs clearly marked not-implemented with TODO comments for future wiring

## Task Commits

Each task was committed atomically:

1. **Task 1: K8s CRD type definitions and YAML manifests** - `c7102ff` (test) -> `f72abcb` (feat)
2. **Task 2: Terraform provider scaffold with resource stubs** - `6ac9a4c` (test) -> `89bf6b9` (feat)

_TDD: each task has separate RED (test) and GREEN (feat) commits._

## Files Created/Modified
- `internal/k8s/crds/types.go` - FlexRoute, FlexConsumer, FlexPlugin Go structs with K8s metav1 embedding
- `internal/k8s/crds/types_test.go` - JSON round-trip and CRD YAML parsing tests
- `internal/k8s/crds/flexroute.yaml` - CRD for FlexRoute (endpoint, method, backend, blocks)
- `internal/k8s/crds/flexconsumer.yaml` - CRD for FlexConsumer (name, org, apiKeys, rateLimit)
- `internal/k8s/crds/flexplugin.yaml` - CRD for FlexPlugin (type native/grpc, config, targets, enabled)
- `internal/terraform/provider.go` - Provider() with schema and ResourcesMap
- `internal/terraform/resources.go` - ResourceRoute, ResourceBackend, ResourceConsumer with CRUD stubs
- `internal/terraform/resources_test.go` - Provider registration, schema validation, stub error tests

## Decisions Made
- Hand-written CRDs avoid controller-gen/kubebuilder dependency while keeping Go types aligned with YAML schemas
- x-kubernetes-preserve-unknown-fields on config objects allows arbitrary JSON without schema constraints
- Terraform CRUD stubs use explicit error returns so any accidental usage fails clearly

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- terraform-plugin-sdk transitive dependencies not resolved by initial `go get`; fixed with `go mod tidy`

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- CRD YAMLs ready for K8s operator reconciler implementation
- Terraform provider ready for CRUD wiring to ControlPlaneClient
- Go types can be imported by operator package for typed reconciliation

## Self-Check: PASSED

All 8 created files verified on disk. All 4 commit hashes verified in git log.

---
*Phase: v03-04-gitops*
*Completed: 2026-03-22*
