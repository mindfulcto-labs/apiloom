# Phase 5: Polish & Ship (v0.3.0)

<domain>
Wire portal mock data to real API calls, integration testing between portal ↔ control plane ↔ gateway, performance optimization.
</domain>

<decisions>
- POL-5.1: Replace Zustand mock stores with TanStack Query hooks hitting real control plane API
- POL-5.2: Integration test: docker compose up → import APIs → portal shows routes → create consumer → generate key → make API call → verify in logs
- POL-5.3: Bundle analysis, lazy loading for heavy pages, SSR optimization
</decisions>
