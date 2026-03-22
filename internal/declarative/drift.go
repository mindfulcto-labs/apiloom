package declarative

import (
	"fmt"
	"time"
)

// DriftReport holds the result of a drift detection comparison between
// desired (manifest) and actual (live) state.
type DriftReport struct {
	Entries   []DiffEntry `json:"entries"`
	Timestamp time.Time   `json:"timestamp"`
}

// HasDrift returns true if there are any differences between desired and actual state.
func (r *DriftReport) HasDrift() bool {
	return len(r.Entries) > 0
}

// Summary returns a human-readable summary of the drift report.
func (r *DriftReport) Summary() string {
	if !r.HasDrift() {
		return "No drift detected"
	}

	var missing, extra, modified int
	for _, e := range r.Entries {
		switch e.Action {
		case DiffCreate:
			missing++
		case DiffDelete:
			extra++
		case DiffUpdate:
			modified++
		}
	}

	return fmt.Sprintf("%d resource(s) drifted: %d missing, %d extra, %d modified",
		len(r.Entries), missing, extra, modified)
}

// DetectDrift compares a manifest against actual live state and returns a
// timestamped drift report. It reuses the existing Diff() engine internally.
//
// Drift categories:
//   - missing (DiffCreate): resource in manifest but not live
//   - extra (DiffDelete): resource live but not in manifest
//   - modified (DiffUpdate): resource exists in both but config differs
func DetectDrift(manifest *GatewayManifest, actualRoutes []RouteManifest, actualBackends []BackendManifest) *DriftReport {
	diff := Diff(manifest, actualRoutes, actualBackends)

	return &DriftReport{
		Entries:   diff.Entries,
		Timestamp: time.Now(),
	}
}
