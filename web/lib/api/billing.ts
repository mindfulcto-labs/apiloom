// ---------------------------------------------------------------------------
// Billing API — real API calls via TanStack Query hooks
// ---------------------------------------------------------------------------
// Mock data has been removed. All billing data is now fetched from the
// control plane API via hooks in ./hooks.ts:
//
//   useBillingPlans, useBillingSubscription, useBillingUsage,
//   useBillingAlerts, useCreateCheckout, useGetPortalURL
//
// This file is kept for any non-hook billing utilities. If none are needed,
// it can be removed entirely.
