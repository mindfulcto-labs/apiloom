# Palantir Ontology Architecture Research
## Foundation for FlexGateway — API Management Operating System

**Date:** 2026-03-20
**Purpose:** Exhaustive research on Palantir's Ontology architecture as the intellectual foundation for FlexGateway's ontology-driven API management platform.

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [The Palantir Platform Stack](#2-the-palantir-platform-stack)
3. [Ontology Core Concepts](#3-ontology-core-concepts)
4. [Ontology Architecture (Backend)](#4-ontology-architecture-backend)
5. [The Three Layers: Semantic, Kinetic, Dynamic Security](#5-the-three-layers-semantic-kinetic-dynamic-security)
6. [Functions: The Computation Layer](#6-functions-the-computation-layer)
7. [Interfaces: Polymorphism and Contracts](#7-interfaces-polymorphism-and-contracts)
8. [The Semantic Layer](#8-the-semantic-layer)
9. [OSDK: The Developer Experience](#9-osdk-the-developer-experience)
10. [Data Integration & Pipelines](#10-data-integration--pipelines)
11. [Security Model](#11-security-model)
12. [AIP: AI Platform Deep Dive](#12-aip-ai-platform-deep-dive)
13. [Applications on the Ontology](#13-applications-on-the-ontology)
14. [Apollo: Operations Platform](#14-apollo-operations-platform)
15. [Rubix: Infrastructure Platform](#15-rubix-infrastructure-platform)
16. [Architecture Patterns](#16-architecture-patterns)
17. [Open Source Alternatives](#17-open-source-alternatives)
18. [FlexGateway Mapping: Complete](#18-flexgateway-mapping-complete)
19. [Technical Implementation in Go](#19-technical-implementation-in-go)
20. [Key Architectural Decisions](#20-key-architectural-decisions)

---

## 1. Executive Summary

Palantir's Ontology is a decision-centric semantic layer that sits between raw data and applications. It maps datasets to real-world entities (objects), defines their relationships (links), specifies allowed mutations (actions), and enforces security at every layer. The Ontology is the single source of truth for both humans and AI agents.

The architecture is built on four platforms working together:
- **Foundry** — Ontology, data integration, semantic layer, application building
- **AIP** — AI platform, LLM grounding in the ontology, agents, guardrails
- **Apollo** — Continuous deployment, operations, self-healing, multi-environment
- **Rubix** — Hardened Kubernetes infrastructure, security, compliance

The core insight for FlexGateway: **the ontology IS the product.** Every API, service, endpoint, consumer, policy, and AI model becomes an object in a typed, linked, governed, queryable graph. Applications, AI agents, and dashboards all read from and write to the same ontology. This eliminates silos, provides a single source of truth, and makes the entire system AI-native from day one.

---

## 2. The Palantir Platform Stack

### Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                    APPLICATIONS                          │
│  Workshop │ Slate │ Object Explorer │ OSDK Apps │ Agents │
├─────────────────────────────────────────────────────────┤
│                   AIP (AI Platform)                      │
│    AIP Logic │ Agent Studio │ AIP Evals │ Automate       │
├─────────────────────────────────────────────────────────┤
│                  THE ONTOLOGY                            │
│   Objects │ Links │ Actions │ Functions │ Interfaces     │
│   ─── Semantic ─── Kinetic ─── Dynamic Security ───     │
├─────────────────────────────────────────────────────────┤
│              DATA INTEGRATION LAYER                      │
│  Pipeline Builder │ Connectors │ Transforms │ Streaming  │
├─────────────────────────────────────────────────────────┤
│         INFRASTRUCTURE (Apollo + Rubix)                  │
│  Continuous Delivery │ Multi-Env │ Self-Healing │ K8s    │
└─────────────────────────────────────────────────────────┘
```

### Platform Roles

| Platform | Role | FlexGateway Equivalent |
|----------|------|------------------------|
| **Foundry** | Data integration, ontology, applications, analytics | FlexGateway Core — ontology engine, dashboard, plugin system |
| **AIP** | LLM integration, agents, AI-powered functions, guardrails | FlexGateway AI Layer — natural language queries, AI agents, auto-remediation |
| **Apollo** | Deployment orchestration, release channels, auto-rollback, SRE | FlexGateway Operator — K8s operator, GitOps, self-healing reconciliation |
| **Rubix** | Hardened K8s, security compliance, FIPS, multi-cloud infra | FlexGateway Infrastructure — secure K8s distribution, compliance |

---

## 3. Ontology Core Concepts

### 3.1 Object Types

An **object type** is the schema definition of a real-world entity or event. Objects are instances of object types. The relationship is analogous to: object type = table definition, object = row.

**Key characteristics:**
- Every object type requires a **backing datasource** (dataset, streaming source, or restricted view)
- Objects have a **primary key** — a unique identifier
- Objects have **properties** — typed fields describing characteristics
- Object types support up to **2,000 properties** (OSv2)
- Object types can be grouped into **object type groups** for organization

**Property base types:**
- Primitives: String, Integer, Long, Double, Boolean, Byte
- Temporal: Date, Timestamp
- Geospatial: Geopoint, Geoshape
- Complex: Struct (nested schema), Array (of any base type)
- Specialized: TimeSeries, Vector (for semantic search), MediaReference, Attachment, CipherText
- Excluded from properties: Map, Decimal, Binary

**Property features:**
- Value formatting and conditional formatting
- Edit-only properties (write but not display)
- Required properties (must have values)
- Mandatory control properties (system-enforced)
- Property reducers (aggregation across linked objects)
- Derived properties (computed from other data or functions)
- Shared properties (reusable definitions across object types)

### 3.2 Link Types

A **link type** defines the schema of a relationship between two object types. Links are instances of those relationships between specific objects.

**Cardinality patterns:**
- **One-to-many / Many-to-one** — backed by datasources on the object types themselves (foreign key pattern)
- **Many-to-many** — require dedicated datasources backing the link type (junction table pattern)
- **Self-referential** — an object type linking to itself (e.g., Employee manages Employee)

**Key constraints:**
- Links cannot cross ontology boundaries (cross-ontology links not supported)
- Links function like database joins — the link type is the join definition, individual links are joined rows
- Links can be created and edited through Actions
- Link types support metadata configuration

### 3.3 Action Types

An **action type** defines a set of coordinated changes to objects, properties, and links that a user can execute as a single transaction. Actions are the operational verbs of the ontology.

**Components:**
- **Parameters** — user inputs with default values, dropdown filtering, security controls, override configurations
- **Rules** — business logic governing when/how actions execute, validation constraints
- **Submission criteria** — conditions determining whether the action can be submitted
- **Side effects** — automated consequences: notifications, webhooks to external systems
- **Function-backed actions** — complex logic via TypeScript/Python functions with batched execution

**Capabilities:**
- Transactional: all changes apply atomically or not at all
- Changes are immediately visible across all applications
- Modified data is captured in writeback datasets
- Actions support undo/revert
- Actions have metrics, logs, and monitoring
- Actions work on interfaces and structs (polymorphic actions)
- Inline edits for direct property modification
- Media and attachment uploads
- Permission-controlled execution
- Scale: up to 10,000 objects per action (OSv2)

### 3.4 Interfaces

An **interface** describes the shape and capabilities of object types, enabling polymorphism. Multiple object types that share a common shape can implement the same interface.

**Key features:**
- Define shared property contracts across object types
- Enable polymorphic queries — query all objects implementing an interface regardless of type
- Interface link types — relationships defined at the interface level
- Interface inheritance — interfaces can extend other interfaces
- Actions on interfaces — write actions that work on any implementing type
- Power reusable widgets — UI components that work with any implementing object type

**Example:** An "Alertable" interface could be implemented by both API and Service object types, allowing a single alerting widget to work with either.

### 3.5 Functions

**Functions** are server-side code units that operate on ontology objects. They serve as the computation layer on top of the data layer.

**Supported languages:** TypeScript (v1 and v2), Python

**Capabilities:**
- Read object properties and traverse links
- Return object sets, computed values, or strings
- Execute ontology edits (create, update, delete objects and links)
- Perform transactions (atomic multi-object operations)
- Call external APIs via Platform SDK
- Run custom aggregations
- Generate unique IDs for new objects
- Work with attachments and media

**Deployment and management:**
- Server-side execution in isolated environments
- Function versioning with version range dependencies
- Published function management
- Distributed execution support
- Instrumentation and telemetry
- Metrics tracking and monitoring dashboards
- Unit testing with stubs for objects, searches, aggregations, dates, users

**Integration points:**
- Action types (function-backed actions)
- Workshop modules (drive widget behavior)
- Object Explorer (custom computations)
- Vertex graph generation
- Dynamic Scheduling
- Pipeline Builder (sidecar execution)
- AIP Logic (LLM-powered function composition)
- Marketplace products

### 3.6 Object Sets

An **object set** is a collection of multiple object instances, analogous to a query result set.

**Operations on object sets:**
- Filtering by property values
- Searching by text
- Aggregating across properties
- Grouping and pivoting
- Ordering and pagination
- Combining sets (union, intersection, difference)

### 3.7 Value Types

**Value types** are semantic wrappers around field types with metadata and constraints. They add domain-specific meaning:
- Base types are defined statically
- Value types are customized within a given space
- Support versioning, permissions, and constraint definitions

---

## 4. Ontology Architecture (Backend)

### 4.1 Service Architecture

The ontology backend is a microservices architecture with three core responsibilities:

```
┌──────────────────────────────────────────────────┐
│            Ontology Metadata Service (OMS)         │
│  Defines: Object Types, Link Types, Action Types   │
│  The schema registry of the ontology               │
├──────────────────────────────────────────────────┤
│         Object Set Service (OSS)                    │
│  Read operations: search, filter, aggregate, load   │
├──────────────────────────────────────────────────┤
│           Actions Service                           │
│  Write operations: applies edits with permissions   │
├──────────────────────────────────────────────────┤
│         Object Databases (Storage)                  │
│  OSv1 (Phonograph) — legacy, sunset June 2026       │
│  OSv2 — next-gen, horizontal scaling                │
├──────────────────────────────────────────────────┤
│         Object Data Funnel                          │
│  Orchestrates data writes from sources + edits      │
│  Reads from datasets, restricted views, streams     │
│  Indexes into object databases                      │
└──────────────────────────────────────────────────┘
```

### 4.2 Object Storage V2 (Current Generation)

OSv2 was built from first principles with a separation of indexing and querying subsystems for horizontal scalability.

**Key specifications:**
- Supports **tens of billions of objects** for a single object type
- Up to **10,000 objects per action** (edit throughput)
- Up to **2,000 properties** per object type
- Search Around limit: 100,000 objects (expandable on request)
- Incremental object indexing (not full reindex)
- Schema migration support after breaking changes
- Streaming datasource support
- Reduced latency for edit observation

### 4.3 Data Flow: Source to Object

```
External Source → Connector → Dataset (raw) → Transform Pipeline →
Dataset (clean) → Object Data Funnel → Object Database (indexed) →
Object Set Service → Applications
```

The Object Data Funnel reads from:
1. Foundry datasources (datasets, restricted views)
2. Streaming datasources (real-time)
3. User edits (from Actions)

It indexes all of these into the object databases, maintaining synchronization with upstream sources.

### 4.4 Indexing and Search

- Objects are indexed for fast querying, searching, and aggregation
- OSv2 uses incremental indexing — only changed objects are reindexed
- Full-text search across object properties
- Semantic search via vector embeddings
- Aggregation engine for complex analytics across object sets

### 4.5 What's the Data Model Underneath?

The underlying model is a **hybrid approach**:
- **Columnar storage** for property data (efficient aggregation and scanning)
- **Graph-like indexing** for link traversal
- **Search index** for full-text and semantic search
- **Write-ahead log** for edit tracking and materialization

This is not a traditional graph database. It is a purpose-built object store with graph capabilities, optimized for:
- High-throughput reads (millions of simultaneous queries)
- Moderate-throughput writes (thousands of edits per second)
- Complex aggregations across large object sets
- Link traversal with bounded depth
- Full-text and semantic search

---

## 5. The Three Layers: Semantic, Kinetic, Dynamic Security

The ontology operates on three distinct but integrated layers:

### 5.1 Semantic Layer (The Nouns)

The semantic layer defines the conceptual model of the domain — what entities exist, how they relate, and what properties they have.

**Components:**
- Object types and their properties
- Link types and cardinality
- Interfaces and shared properties
- Value types with semantic constraints
- Structs for complex nested data

**Purpose:** Transform raw data (tables, columns, rows) into business-meaningful concepts (Customer, Order, Shipment) that both humans and AI can understand.

### 5.2 Kinetic Layer (The Verbs)

The kinetic layer defines the operations that can be performed — what changes are allowed, who can make them, and what happens when they do.

**Components:**
- Action types with rules and parameters
- Functions (TypeScript, Python) for complex logic
- Side effects (notifications, webhooks)
- Writeback to operational systems
- AIP Logic for LLM-powered operations

**Purpose:** Enable change within organizational controls. Actions are not arbitrary SQL updates — they are governed, validated, auditable business operations.

### 5.3 Dynamic Security Layer (The Guardrails)

The security layer governs who can see what, who can do what, and under what conditions.

**Components:**
- Object security policies (row-level security)
- Property security policies (column-level security)
- Mandatory controls (markings, organizations, classifications)
- Discretionary controls (roles, permissions)
- Action permissions (who can execute which actions)
- Function permissions (who can call which functions)

**Purpose:** Ensure governance without impeding operations. Security follows the data through all transformations and applications.

---

## 6. Functions: The Computation Layer

### 6.1 What Functions Are

Functions are server-side code that runs against the ontology. They accept ontology objects, properties, and primitive values as inputs, and can return computed values, object sets, or execute ontology edits.

### 6.2 TypeScript Functions

**v1 features:** Decorators, ontology edits, undefined value handling, debugging, NPM dependency support
**v2 features:** All of v1 plus transactions (atomic multi-object operations), improved ontology edit API, migration path from v1

### 6.3 Python Functions

- Object-level functions
- Custom aggregation creation
- Ontology edits
- Pipeline Builder integration (sidecar execution)
- Workshop and Quiver integration
- Local development support

### 6.4 How Functions Compose

Functions can:
- Call other functions (composition)
- Be triggered by Actions (function-backed actions)
- Be triggered by Automate (scheduled/event-driven execution)
- Be used in Workshop widgets (drive UI behavior)
- Be published and consumed by other teams (versioned APIs)
- Be used as AIP Logic tools (AI can call functions)

### 6.5 Function Governance

- **Permissions:** Function-level access control
- **Versioning:** Semantic versioning with range dependencies
- **Testing:** Full unit test support with stubs for ontology objects, searches, aggregations
- **Monitoring:** Instrumentation, telemetry, metrics dashboards
- **Error handling:** User-facing error messages, action logging

### 6.6 FlexGateway Mapping

| Palantir Functions | FlexGateway Equivalent |
|---|---|
| TypeScript/Python Functions | Go Plugin Functions / WebAssembly Plugins |
| Function-backed Actions | Plugin-backed Operations (deploy, scale, route) |
| Ontology Edits | Ontology Mutations via Go SDK |
| Function Versioning | Plugin Versioning + Semantic Versioning |
| Function Testing | Plugin Test Framework |
| AIP Logic Functions | AI Agent Tool Functions |
| Automate-triggered Functions | Event-driven Plugin Execution (K8s events, traffic signals) |

---

## 7. Interfaces: Polymorphism and Contracts

### 7.1 What Interfaces Are

Interfaces are abstract type definitions that describe a common shape shared by multiple object types. They enable polymorphism — writing code, queries, and UI components that work with any object type implementing the interface.

### 7.2 How They Work

1. **Define an interface** with properties and link types
2. **Object types implement** the interface by mapping their properties to interface properties
3. **Applications query** the interface — getting results from all implementing types
4. **Actions operate** on interfaces — a single action works on any implementing type
5. **Interfaces extend** other interfaces — inheritance hierarchy

### 7.3 Why Interfaces Matter

Without interfaces, you must write separate logic for each object type. With interfaces:
- A "Monitorable" interface on APIs, Services, and Endpoints lets a single dashboard widget show metrics for all three
- An "Alertable" interface lets one alerting system work across the entire ontology
- A "Billable" interface lets one billing system track costs for APIs, AI models, and compute resources

### 7.4 FlexGateway Interface Design

| Interface | Properties | Implementing Object Types |
|---|---|---|
| `Monitorable` | metrics_endpoint, latency_p99, error_rate, throughput | API, Service, Endpoint, AIModel, Plugin |
| `Securable` | security_policies[], auth_method, tls_enabled | API, Endpoint, Route, Consumer |
| `Billable` | cost_per_call, total_cost, billing_account | API, AIModel, Plugin, Consumer |
| `Deployable` | version, environment, replicas, health_status | Service, Plugin, AIModel, Gateway |
| `Versionable` | version, changelog, previous_version | API, Plugin, Policy, Schema |
| `Ownable` | owner_team, owner_user, contact_channel | API, Service, Consumer, Plugin |
| `Alertable` | alert_rules[], notification_channels[], severity | API, Service, Endpoint, Gateway |

---

## 8. The Semantic Layer

### 8.1 What It Is

The semantic layer is the core of the ontology. It sits between raw data and applications, transforming tables-and-columns into business-meaningful concepts that both humans and AI can reason about.

**Without a semantic layer:** Applications query tables. Users see column names like `svc_endpoint_id`, `p99_lat_ms`. AI has no context about what data means.

**With a semantic layer:** Applications query objects. Users see "API Gateway — /users endpoint — 99th percentile latency: 45ms". AI understands that this is a performance metric for a specific endpoint owned by a specific team.

### 8.2 How It Provides Meaning

The semantic layer adds context to raw data through:

1. **Object type definitions** — "this data represents an API endpoint"
2. **Property descriptions** — "this number is latency in milliseconds"
3. **Link types** — "this endpoint belongs to this service, which is owned by this team"
4. **Value types** — "this string is a URL" or "this number is a cost in USD"
5. **Interfaces** — "this object is Monitorable, meaning it has metrics"
6. **Business rules** (via Functions) — "latency over 500ms is an SLA violation"
7. **Actions** — "you can deploy a new version of this API"

### 8.3 How It Enables AI

The semantic layer is what makes the ontology AI-native:

- **LLMs can understand** "what are the slowest APIs?" because objects have meaning
- **LLMs can take action** "deploy API v2" because Actions are defined in the ontology
- **LLMs don't hallucinate** because they're grounded in real ontology data, not generating answers from training data
- **LLMs respect permissions** because the security layer constrains what the AI can see and do
- **Different personas see different views** of the same ontology based on their roles and permissions

### 8.4 Semantic Layer for FlexGateway

In FlexGateway, the semantic layer transforms:
- Raw Envoy/NGINX access logs → **Request** objects with properties (latency, status, consumer, endpoint)
- Kubernetes pod metadata → **Service** objects linked to **Endpoint** objects
- OpenAPI specs → **API** objects with **Schema** objects and **Endpoint** objects
- Authentication tokens → **Consumer** objects linked to **Team** objects
- Rate limit configs → **Policy** objects linked to **Endpoint** objects

This means an AI agent can understand: "Team Alpha's /payments API is getting 429s because the rate limit policy allows 100 req/s but Consumer Acme Corp is sending 500 req/s" — all from the ontology, no custom code required.

---

## 9. OSDK: The Developer Experience

### 9.1 What OSDK Is

The Ontology Software Development Kit (OSDK) generates type-safe client libraries from the ontology schema. Developers use these to interact with ontology objects from external applications.

### 9.2 Supported Languages

- **TypeScript** (NPM) — OSDK 2.0 with linear scaling
- **Python** (Pip/Conda)
- **Java** (Maven)
- **Any language** via OpenAPI specification generation

### 9.3 Core Capabilities

```typescript
// TypeScript OSDK Example — querying objects
const slowAPIs = await client.ontology.objects.API
  .where(API.latency_p99.gt(500))
  .orderBy(API.latency_p99, "desc")
  .take(10);

// Executing an action
await client.ontology.actions.DeployAPI.execute({
  api: "my-api",
  version: "2.0.0",
  environment: "production"
});

// Aggregation
const errorsByTeam = await client.ontology.objects.API
  .aggregate(API.error_rate.avg())
  .groupBy(API.owner_team);
```

### 9.4 Key Features

- **Type safety** — generated types match ontology schema exactly
- **Scoped tokens** — limited to specific ontological entities + user permissions
- **Object set queries** — filter, sort, paginate, aggregate
- **Action execution** — type-safe parameters with validation
- **Real-time updates** — subscriptions to object changes
- **Pagination** — cursor-based for large result sets

### 9.5 FlexGateway SDK Design

```go
// FlexGateway Go SDK Example (inspired by OSDK)
apis, err := client.Objects.API.
    Where(api.LatencyP99.Gt(500)).
    OrderBy(api.LatencyP99, flex.Desc).
    Limit(10).
    Execute(ctx)

// Execute an action
err = client.Actions.DeployAPI.Execute(ctx, &DeployAPIParams{
    API:         "my-api",
    Version:     "2.0.0",
    Environment: "production",
})

// Aggregation
stats, err := client.Objects.API.
    Aggregate(api.ErrorRate.Avg()).
    GroupBy(api.OwnerTeam).
    Execute(ctx)
```

The Go SDK would be generated from the ontology schema (similar to how OSDK generates TypeScript types). Plugins interact with the ontology through this SDK.

---

## 10. Data Integration & Pipelines

### 10.1 Pipeline Architecture

Palantir's data integration follows a structured progression:

```
External Sources → Connectors → Raw Datasets → Transform Pipelines →
Clean Datasets → Ontology Mapping → Indexed Objects → Applications
```

### 10.2 Pipeline Builder

Pipeline Builder is the primary visual tool for transforming raw data into ontology objects.

**Input sources:** Datasets, generated data, dataset syncs, media sets
**Processing modes:** Batch (full/incremental), Streaming (Apache Flink)

**Transform capabilities:**
- Data manipulation: filter, select, rename, flatten, deduplicate
- Joins: inner, left, outer, anti, semi, cross, geospatial
- Aggregation: group-by, windowed aggregations, pivots
- Array/Map operations: explode, transform, manipulate
- File parsing: CSV, JSON, Excel, XML, GeoJSON, Shapefile
- Geospatial: geometry operations, H3 indexing, distance calculations
- Advanced: clustering, pattern mining, time-series, **LLM-powered transforms**

**Ontology outputs:**
- Create ontology objects from pipeline results
- Map pipeline columns to object properties
- Create link types from join relationships
- Sync time series and geotemporal data
- Streaming pipelines for near-real-time object updates

### 10.3 Data Integration Framework

Foundry provides 200+ pre-built connectors:
- Enterprise systems (SAP, Oracle, Microsoft Dynamics)
- Cloud platforms (AWS, Azure, GCP)
- SaaS applications (Salesforce, HubSpot)
- Databases (PostgreSQL, Snowflake, BigQuery)
- File systems (S3, SFTP, Azure Blob)

**Sync mechanisms:**
- Batch syncs (full or incremental)
- Streaming syncs (real-time)
- Change Data Capture (CDC)
- Virtual Tables (query without replication)
- Webhooks and event-driven ingestion

### 10.4 FlexGateway Auto-Population Pipeline

This is the "invisible" requirement — the ontology populates itself from gateway traffic.

```
┌─────────────────────────────────────────────────────────┐
│                 DATA SOURCES                             │
│  Envoy access logs │ K8s API │ OpenAPI specs │ Metrics   │
│  Auth tokens │ Rate limit configs │ DNS records           │
├─────────────────────────────────────────────────────────┤
│              INGESTION LAYER                             │
│  Log Collector (Vector/Fluent) │ K8s Informer │ Webhook  │
│  OpenAPI Parser │ Prometheus Scraper │ DNS Watcher        │
├─────────────────────────────────────────────────────────┤
│              TRANSFORM LAYER                             │
│  Traffic → Request objects                               │
│  K8s Pods → Service objects                              │
│  OpenAPI Specs → API + Endpoint objects                  │
│  Auth Configs → Consumer objects                         │
│  Rate Limits → Policy objects                            │
│  Metrics → Metric objects (time series)                  │
├─────────────────────────────────────────────────────────┤
│              ONTOLOGY INDEXING                            │
│  Object Data Funnel equivalent                           │
│  Incremental indexing │ Link inference │ Deduplication    │
├─────────────────────────────────────────────────────────┤
│              ONTOLOGY (Objects + Links)                   │
│  API ←→ Service ←→ Endpoint ←→ Consumer ←→ Policy       │
└─────────────────────────────────────────────────────────┘
```

---

## 11. Security Model

### 11.1 Palantir's Security Architecture

Foundry implements a multi-layered authorization system:

**Layer 1: Mandatory Controls (cannot be bypassed)**
- **Organizations** — strict silos between groups of users and resources
- **Markings** — classify sensitive data (PII, financial, classified)
- **Classifications** — CBAC for government use (FOUO, SECRET, TOP SECRET)
- All mandatory controls propagate through data lineage — downstream data inherits controls

**Layer 2: Discretionary Controls (granted per resource)**
- **Roles** — grant operations (view, edit, manage) on specific resources
- **Granular policies** — row/column-level access based on user attributes (user ID, group ID)
- **Restricted views** — virtual datasets showing only permitted rows

**Layer 3: Object Permissioning**
- **Object security policies** — row-level security on ontology objects
- **Property security policies** — column-level security on specific properties
- **Cell-level security** — combining row + column policies
- **Multi-datasource object types** — security across distributed data
- **Edit permissions** — who can modify objects and links via Actions

### 11.2 Security and AI

When AIP agents operate:
- They inherit the calling user's permissions
- They can only see objects the user can see
- They can only execute actions the user is authorized to run
- Every AI action is logged and auditable
- AI-proposed changes can be staged for human review before execution

### 11.3 FlexGateway Security Mapping

| Palantir Security | FlexGateway Equivalent |
|---|---|
| Organizations | Tenants / Namespaces |
| Markings | Data classification tags (PII, financial) |
| Roles | RBAC roles (admin, developer, viewer) |
| Object security policies | OpenFGA relationship-based policies |
| Property security policies | Field-level masking (hide API keys, tokens) |
| Restricted views | Scoped views per team/consumer |
| Action permissions | Who can deploy, who can change policies |
| AI permissions | AI agent inherits calling user's scope |

**OpenFGA integration:**

```
// OpenFGA authorization model for FlexGateway
type api
  relations
    define owner: [team]
    define viewer: [user, team] or owner
    define deployer: [user, team] or owner
    define policy_admin: [user] or owner

type endpoint
  relations
    define parent: [api]
    define viewer: viewer from parent
    define rate_limit_admin: policy_admin from parent

type consumer
  relations
    define subscriber: [user, team]
    define api_access: [api]
```

---

## 12. AIP: AI Platform Deep Dive

### 12.1 Architecture: AI Grounded in the Ontology

AIP's fundamental architecture: LLMs operate **within** the ontology, not alongside it. The ontology provides:

1. **Data grounding** — AI reasons over real objects, not training data
2. **Logic binding** — AI uses existing business rules, ML models, and functions as tools
3. **Action synchronization** — AI proposes changes to ontology objects, which sync to operational systems
4. **Security enforcement** — AI respects all permissions, markings, and classifications

### 12.2 Core AIP Components

**AIP Logic** — No-code LLM function builder
- Engineer prompts, test, evaluate, deploy — all without code
- Functions accept inputs (ontology objects, text) and return outputs (objects, strings, edits)
- Can extract unstructured information into ontology objects
- Can resolve conflicts, optimize allocations, manage disruptions
- Functions run within Palantir's security model
- Integration with Automate: "ontology edits can be automatically applied or staged for human review"

**AIP Agent Studio** — Build production agents
- Agents are "interactive assistants equipped with enterprise-specific information and tools"
- Powered by LLMs + Ontology + Documents + Custom Tools
- Three context sources:
  1. Ontology context — enterprise data models and relationships
  2. Document context — custom documentation
  3. Custom function-backed context — tailored data retrieval
- Agents can read and write to the ontology
- Agents update application state
- Deploy via Workshop widgets, OSDK apps, or Platform APIs

**AIP Evals** — Test and evaluate AI functions
- Test cases and evaluation criteria
- Systematic debugging and model comparison
- Variance examination across LLM-based functions
- Foundation for stable production AI workflows

**AIP Threads** — Ad-hoc AI interaction
- Drag-drop documents or select resources
- No technical setup required
- LLM performs tasks and ad-hoc analyses

**AIP Automate** — Scheduled/event-driven AI execution
- Define AI-driven automations with scoped boundaries
- Execute when new data arrives or conditions are met
- Ontology edits can be auto-applied or staged for human review

**AIP Assist** — Platform-wide AI support
- LLM-powered help across all Foundry applications
- Context-aware responses based on current application state

### 12.3 The Tool Factory

The ontology's "Tool Factory" converts existing data, models, and processes into AI-tuned tools:
- Both humans and AI use the same tools interchangeably
- Tools run functions, conduct ontology-backed queries, apply actions
- All governed by security framework

### 12.4 How AIP Handles Key Challenges

**Hallucination prevention:**
- AI is grounded in the ontology — it sees real objects, not imagined data
- Responses are backed by specific objects with citation support
- The ontology constrains what the AI "knows" to what actually exists

**Authorization:**
- AI inherits the calling user's permissions
- Scoped tokens limit access to specific ontology entities
- Every AI query respects object/property security policies

**Audit:**
- Every AI action is logged
- Full introspection into data and logic that produced decisions
- "Feedback-Driven AI Ops" captures AI execution + human evaluation

**Multi-step reasoning:**
- Agents use tools sequentially to solve complex problems
- Each tool call is grounded in ontology state
- Scenarios can be generated and examined before committing

**Tool use / Function calling:**
- AIP Logic functions become agent tools automatically
- Actions become agent tools automatically
- Agents can chain: query ontology → compute via function → propose action → human review

### 12.5 Agent Maturity Model

Palantir defines four tiers:
1. **Tier 1:** Ad-hoc analysis (AIP Threads) — chatbot-style
2. **Tier 2:** Task-specific agents with configuration — focused assistants
3. **Tier 3:** Agentic applications integrated into systems — embedded AI
4. **Tier 4:** Automated agents as functions (AIP Automate) — fully autonomous

### 12.6 FlexGateway AI Layer Design

```
┌─────────────────────────────────────────────────────────┐
│              FlexGateway AI Layer                         │
├─────────────────────────────────────────────────────────┤
│  Natural Language Queries                                │
│  "What APIs are over their SLA budget?"                  │
│  "Show me all endpoints with no rate limit"              │
│  "Why is the /payments endpoint slow?"                   │
│  → Translated to ontology queries via Graph RAG          │
├─────────────────────────────────────────────────────────┤
│  AI Agent Actions (human-in-the-loop)                    │
│  "Fix the rate limit on /payments" → proposes Action     │
│  "Deploy v2 of the auth service" → stages deployment     │
│  "Alert Team Alpha about the latency spike" → sends      │
│  → All actions staged for human review by default        │
├─────────────────────────────────────────────────────────┤
│  Autonomous AI Operations (Tier 4)                       │
│  Auto-scale on traffic surge                             │
│  Auto-block abusive consumer                             │
│  Auto-failover on health check failure                   │
│  → Bounded automation with defined SLOs                  │
├─────────────────────────────────────────────────────────┤
│  AI Grounding                                            │
│  All queries against the ontology graph                  │
│  All actions through the ontology action system          │
│  All permissions through OpenFGA                         │
│  All operations logged and auditable                     │
└─────────────────────────────────────────────────────────┘
```

---

## 13. Applications on the Ontology

### 13.1 Application Types

Palantir provides six primary ontology-aware applications:

| Application | Description | User Persona | FlexGateway Equivalent |
|---|---|---|---|
| **Workshop** | Low-code drag-and-drop app builder with ontology widgets | Business user, analyst | FlexGateway Dashboard (Grafana + custom widgets) |
| **Slate** | Code-based app builder (HTML/CSS/JS) for custom UIs | Developer | Custom FlexGateway UIs via OSDK |
| **Object Explorer** | Search, filter, aggregate across object sets | Analyst, operator | FlexGateway Object Browser |
| **Object Views** | Central hub for all info about one object | All personas | API/Service detail pages |
| **Quiver** | Advanced analytical workflows with charting | Data analyst | Advanced analytics dashboards |
| **Carbon** | Curated workspaces combining multiple resources | Manager, executive | FlexGateway Overview/Status pages |

### 13.2 Workshop Widget Categories

Workshop uses ontology objects as the data layer for all widgets:

- **Core Display:** Object Table, Object List, Object View, Property List, Links
- **Visualization:** Chart XY, Vega Chart, Map, Gantt, Pie, Timeline, Pivot Table, Metric Card
- **Filtering:** Filter List, Object Dropdown, String Selector, Date Picker, Text Input
- **Event/Action:** Button Group, Tabs, Comments, Inline Action Form
- **AIP Widgets:** AIP Analyst, AIP Agent, AIP Generated Content

Every widget reads from the ontology. Every action writes to the ontology. The UI is a thin layer on top of the semantic model.

### 13.3 How Applications Use the Ontology

```
User selects "APIs with high latency" filter
  → Widget queries Object Set: API.where(latency_p99 > 500)
  → Ontology returns matching objects
  → Widget displays table with object properties
  → User clicks "Deploy fix" button
  → Button triggers Action: DeployAPI(api, version, env)
  → Action executes function-backed logic
  → Objects updated in ontology
  → All widgets refresh with new state
```

### 13.4 Workflow Types

- **Exploratory** — user-defined, iterative (Object Explorer, Quiver)
- **Workflow-specific** — builder-configured, fit-for-purpose (Workshop, Slate)
- **Walk-up usable** — zero configuration needed (Object Views)
- **Customizable** — requires builder investment (Workshop dashboards)

---

## 14. Apollo: Operations Platform

### 14.1 What Apollo Does

Apollo is the continuous delivery and Day 2 operations platform. It manages deployment of all Palantir software across any environment — cloud, on-prem, edge, air-gapped.

### 14.2 Core Architecture

**Hub-Spoke model:**
- Apollo Hub = central control plane
- Spoke Environments = Kubernetes clusters running workloads
- Each spoke has an Apollo agent
- Hub coordinates deployments across all spokes

**Release Channels:**
- Tiered promotion: dev → staging → canary → production
- SLO-based gating: promote only when health criteria are met
- Soak times: minimum time in each channel before promotion
- Automatic rollback if SLOs are violated

### 14.3 Key Capabilities

**Autonomous Deployment:**
- Register products, encode SLAs, constraints, security policies
- Apollo handles what/where/how to safely upgrade
- Constraint-based: respects inter-service dependencies, schema versions, health

**Canary Analysis:**
- Incremental rollout with automated evaluation
- Automatic rollback on SLO violation
- No human intervention required for safe deployments

**Day 2 Operations:**
- SLO-based health monitoring
- Automatic remediation and recalls
- Vulnerability management with CVE scanning
- SBOM data for supply chain visibility

**Change Management:**
- Intelligent approval policies
- Who can make changes and when
- Full audit trail

**Software Control Center:**
- Live visibility across all environments
- Install, rollback, recall at click of a button
- Auto-discovery of software landscape
- Live software catalog with metadata

### 14.4 Multi-Environment Support

Apollo deploys across:
- AWS, Azure, GCP
- Private cloud, on-premises
- Hybrid cloud
- Air-gapped networks
- Ruggedized/edge environments

### 14.5 FlexGateway Operations Mapping

| Apollo Feature | FlexGateway Equivalent |
|---|---|
| Hub-Spoke model | FlexGateway Control Plane + K8s Operators per cluster |
| Release Channels | GitOps promotion (Argo CD / Flux) with environments |
| Canary analysis | Progressive delivery (Flagger / Argo Rollouts) |
| SLO-based gating | Ontology-aware SLO checks (query ontology for health) |
| Auto-rollback | Automatic rollback on degradation (reconciliation loop) |
| Auto-remediation | Self-healing: ontology desired state vs actual state |
| Software catalog | Ontology IS the catalog (every service is an object) |
| Vulnerability scanning | Container scanning + SBOM integration |
| Multi-environment | Multi-cluster, multi-region, hybrid cloud |
| Air-gapped support | Offline Helm charts, local plugin registry |
| Change management | GitOps + approval workflows + ontology action audit |

**Self-healing reconciliation loop:**
```
Ontology Desired State: API v2.0, 3 replicas, rate limit 1000/s
Actual State (K8s): API v1.9, 2 replicas, rate limit 500/s

→ Reconciler detects drift
→ Creates Action: "Reconcile API configuration"
→ Applies changes to bring actual state to desired state
→ Updates ontology with new actual state
→ Logs action for audit
```

---

## 15. Rubix: Infrastructure Platform

### 15.1 What Rubix Is

Rubix is Palantir's hardened Kubernetes platform — a carefully configured Linux + Kubernetes system designed for security, stability, and scalability.

### 15.2 Architecture

**Two-part design:**
1. **Rubix App Platform** — opinionated K8s OS with hardened configs
2. **Rubix Control Plane** — scalable security and development infrastructure

### 15.3 Key Capabilities

- FIPS-validated Envoy for end-to-end encryption
- Deny-by-default firewalls (least-privilege)
- Kubernetes compliance operator
- Immutable nodes with image-based updates
- PodDisruptionBudgets for zero-downtime upgrades
- Dynamic GPU/CPU scaling
- Network policy management via simplified APIs
- Best-in-class networking: Cilium, Envoy, Cert-Manager, Vault

### 15.4 Compliance

Rubix is the backbone of Palantir's FedRAMP High, DoD DISA IL-5/IL-6, and CMMC authorizations.

### 15.5 FlexGateway Infrastructure Mapping

| Rubix Feature | FlexGateway Equivalent |
|---|---|
| Hardened K8s | Standard K8s with security-hardened configs (CIS benchmarks) |
| FIPS encryption | TLS everywhere via cert-manager + Envoy |
| Deny-by-default networking | Network policies + service mesh (Cilium/Istio) |
| Immutable nodes | Immutable container images, no SSH access |
| Compliance operator | OPA/Gatekeeper for policy enforcement |
| Multi-cloud support | Cloud-agnostic Helm charts + Terraform modules |

---

## 16. Architecture Patterns

### 16.1 Palantir's Recommended Ontology Design Patterns

Based on the Architecture Center and documentation:

**Pattern 1: Single Source of Truth**
Every piece of business data exists as an ontology object. Applications never bypass the ontology to read raw data directly.

**Pattern 2: Actions as the Only Write Path**
No direct database writes. All mutations go through Actions, which enforce business rules, permissions, and audit logging.

**Pattern 3: Functions for Computation**
Business logic lives in Functions, not in application code. Applications are thin UIs on top of the ontology.

**Pattern 4: Interfaces for Reusability**
Define interfaces for cross-cutting concerns (monitoring, security, billing). Build widgets and logic against interfaces, not concrete types.

**Pattern 5: Backing Datasets as Source of Truth for State**
Objects are backed by datasets that store the actual data. The ontology is an indexed view on top of this data. Edits write back to datasets.

**Pattern 6: Security at the Ontology Layer**
Don't implement security in applications. Implement it in the ontology (object/property security policies). Applications inherit security automatically.

**Pattern 7: Pipeline-Driven Ontology Population**
Raw data flows through transform pipelines into clean datasets that back object types. The pipeline is the bridge between messy reality and clean ontology.

**Pattern 8: AI as an Ontology Consumer**
AI agents are just another consumer of the ontology — with the same security model, the same actions, the same objects. They don't get special access.

### 16.2 Palantir Architecture Patterns Applied to FlexGateway

**Pattern: Ontology-First API Management**
```
Traditional approach: APIs defined in config files → deployed → monitored separately
FlexGateway approach: APIs ARE ontology objects → config, deployment, monitoring,
  security, billing all derive from the same object graph
```

**Pattern: Traffic-Driven Ontology Population**
```
Traditional: Manually register APIs and configure monitoring
FlexGateway: Traffic flows through the gateway → ontology auto-populates
  New endpoint appears in traffic → EndpointDiscovered event →
  creates Endpoint object → links to Service → applies default policies
```

**Pattern: Git-Like Ontology Branching**
```
Palantir uses ontology branches for change management
FlexGateway: Propose changes on a branch → review → merge
  "Upgrade API from v1 to v2" exists as a proposal
  Reviewers see the diff: what objects change, what links break
  Merge applies all changes atomically
```

**Pattern: Ontology-Powered Self-Healing**
```
The ontology stores desired state and actual state
Reconciliation loop continuously compares them
Drift detected → Action created → changes applied automatically
This is the K8s reconciliation pattern elevated to the semantic layer
```

**Pattern: Persona-Based Ontology Views**
```
Platform Engineer sees: Services, Deployments, Infrastructure, Scaling
API Developer sees: APIs, Endpoints, Schemas, Testing
Security Engineer sees: Policies, Certificates, Authentication, Audit
Business Stakeholder sees: Costs, SLAs, Consumer Usage, Revenue
Same ontology, different views — powered by interfaces and permissions
```

---

## 17. Open Source Alternatives

### 17.1 LinkedIn DataHub

**What it is:** Open-source metadata search and discovery platform
**Architecture:** Microservices with relational DB (document store) + Elasticsearch (search) + graph DB (JanusGraph/Neo4j) + Kafka (event streaming)
**Entity model:** Schema-first with Pegasus schema language (PDL). Entities have Aspects (metadata facets) and Relationships.
**Relevance to FlexGateway:** DataHub's entity model is the closest open-source analog to Palantir's ontology. Its schema-first approach with typed entities, relationships, and aspects maps well to FlexGateway's needs.

**What to steal:**
- Schema-first entity definition (PDL → Go structs)
- Aspect model (attach metadata to entities from different sources)
- Event-driven ingestion via Kafka/NATS
- Search integration with Elasticsearch

### 17.2 Apache Atlas

**What it is:** Data governance and metadata framework (originally Hadoop-focused)
**Architecture:** JanusGraph (graph persistence) + Solr (search) + Kafka (events)
**Entity model:** Graph-based with type system, classifications, and business metadata
**Relevance to FlexGateway:** Atlas's type system with classifications and governance hooks is useful, but it's heavily tied to the Hadoop ecosystem.

**What to steal:**
- Classification/tagging system for ontology objects
- Lineage tracking through data transformations
- Hook-based metadata ingestion

### 17.3 Spotify Backstage Software Catalog

**What it is:** Open-source developer portal with a software catalog
**Architecture:** YAML-based entity definitions stored alongside code, harvested into a central catalog
**Entity model:** Opinionated kinds (Component, API, Resource, System, Domain, Group, User) with typed relations

**Entity kinds mapped to FlexGateway:**

| Backstage Kind | FlexGateway Object Type |
|---|---|
| Component | Service, Plugin |
| API | API (with OpenAPI/gRPC/GraphQL spec) |
| Resource | Database, Cache, MessageQueue |
| System | ServiceGroup, Application |
| Domain | BusinessDomain, Team |
| User | Consumer, Developer |
| Group | Team, Organization |

**Relations:** dependsOn, dependencyOf, providesApis, consumesApis, ownedBy, partOf

**What to steal:**
- YAML-based entity definitions (developer-friendly)
- Relations model (simple, well-understood)
- Visibility levels for APIs (public, restricted, private)
- The "software graph" concept — entities + relationships
- Plugin system for extending the catalog

**Critical insight from Backstage:** "The Software Catalog is intended to capture human mental models using entities and their relationships rather than an exhaustive inventory of all possible things." FlexGateway should do the same — model what matters to the teams using it.

### 17.4 TypeDB

**What it is:** Open-source knowledge graph database with strong typing
**Architecture:** Rewritten in Rust (v3.0, Dec 2024), entity-relationship model with type hierarchies
**Query language:** TypeQL — reads close to natural language with strong type safety

**Why it matters for AI agents:**
- Entities, relationships, and functions with semantic precision
- Relationships have roles (not just edges)
- Invalid states are impossible at the database level
- Agents can query the type system itself (introspection)
- Functions encode domain logic that agents use directly
- Multi-agent coordination via shared ontological queries

**Key argument from TypeDB:** Agents without ontological grounding fail in predictable ways:
1. Create invalid states (book shipments before orders are approved)
2. Cannot explain decisions (no traceable reasoning)
3. Cannot self-validate (no way to check if operations are allowed)
4. Confuse concepts (different terms for same thing across systems)

**What to steal:**
- Type system with enforcement (not just metadata)
- Queryable schema (agents can discover what exists)
- Functions as encoded domain logic
- Role-based relationships (not just entity-entity edges)

### 17.5 Dgraph

**What it is:** Distributed GraphQL database written in Go
**Architecture:** Horizontally scalable, ACID transactions, consistent replication
**Query language:** GraphQL + DQL (Dgraph Query Language)
**Relevance:** Production-ready Go graph database, used at Fortune 500 companies

**What to steal:**
- Go-native graph storage
- GraphQL API over the graph
- Horizontal scaling patterns
- ACID transaction support

### 17.6 Cayley

**What it is:** Open-source graph database inspired by Google's Knowledge Graph (Freebase)
**Architecture:** Modular backends (LevelDB, MongoDB, PostgreSQL), RDF support
**Query language:** Gizmo (Gremlin dialect), MQL, GraphQL
**Relevance:** Go-native, lightweight, designed for knowledge graphs

**What to steal:**
- Lightweight Go graph library
- Multiple backend support
- RDF/linked data patterns

### 17.7 Ent (entgo.io)

**What it is:** Entity framework for Go — ORM with graph capabilities
**Architecture:** Code-generated from schema, supports PostgreSQL, MySQL, SQLite
**Relevance:** Go-native, type-safe entity modeling with relationships

**What to steal:**
- Schema-as-code pattern (Go structs generate everything)
- Edge (relationship) system
- Eager/lazy loading of related entities
- Migration support
- Hook system for entity lifecycle events

### 17.8 OpenFGA

**What it is:** Open-source fine-grained authorization engine (Google Zanzibar implementation)
**Architecture:** Go-based, relationship-based access control, 1M RPS, 100B relationships
**Relevance:** THE authorization layer for FlexGateway's ontology

**What to steal:**
- Authorization model for ontology objects
- Relationship-based permissions (user-relation-object tuples)
- Permission inheritance through relationships
- Go SDK with direct library embedding
- Proven at massive scale

### 17.9 Comparison Matrix

| Feature | DataHub | Atlas | Backstage | TypeDB | Dgraph | Ent | OpenFGA |
|---|---|---|---|---|---|---|---|
| Language | Java | Java | TypeScript | Rust | Go | Go | Go |
| Entity Model | Schema-first | Graph types | YAML kinds | Typed ontology | GraphQL | Go structs | Tuples |
| Relationships | Aspects | Graph edges | Relations | Typed roles | Edges | Edges | Tuples |
| Search | Elasticsearch | Solr | PostgreSQL | TypeQL | GraphQL | SQL | N/A |
| Real-time | Kafka | Kafka | Polling | N/A | Subscriptions | Hooks | N/A |
| Authorization | N/A | Classifications | N/A | Built-in | ACLs | Hooks | Core feature |
| AI-Ready | Moderate | Low | Low | High | Moderate | Low | N/A |
| Go-Native | No | No | No | No | Yes | Yes | Yes |

---

## 18. FlexGateway Mapping: Complete

### 18.1 Object Type Mapping

| Palantir Concept | FlexGateway Object Type | Properties |
|---|---|---|
| Object Type | **API** | name, version, protocol (REST/gRPC/GraphQL), status, openapi_spec, owner_team |
| Object Type | **Service** | name, namespace, cluster, replicas, health_status, image, port |
| Object Type | **Endpoint** | path, method, protocol, latency_p99, error_rate, throughput_rps |
| Object Type | **Consumer** | name, api_key_hash, rate_limit, plan, team, usage_total |
| Object Type | **Team** | name, slack_channel, email, oncall_rotation, cost_budget |
| Object Type | **Policy** | name, type (rate_limit/auth/cors/transform), config_json, priority |
| Object Type | **AIModel** | name, provider, model_id, cost_per_token, latency_avg, context_window |
| Object Type | **Agent** | name, type, tools[], model, system_prompt, permissions |
| Object Type | **Plugin** | name, version, type (wasm/go/lua), status, config_schema |
| Object Type | **Gateway** | name, cluster, region, version, config, health |
| Object Type | **Route** | path_pattern, methods[], upstream_service, load_balancer, timeout |
| Object Type | **Certificate** | domain, issuer, expiry, auto_renew, status |
| Object Type | **Schema** | name, version, format (openapi/protobuf/graphql), content |
| Object Type | **Request** | timestamp, endpoint, consumer, status_code, latency_ms, bytes |

### 18.2 Link Type Mapping

| Link Type | From → To | Cardinality |
|---|---|---|
| `api_belongs_to_service` | API → Service | many-to-one |
| `api_has_endpoints` | API → Endpoint | one-to-many |
| `api_owned_by_team` | API → Team | many-to-one |
| `consumer_subscribes_to_api` | Consumer → API | many-to-many |
| `policy_applies_to_endpoint` | Policy → Endpoint | many-to-many |
| `policy_applies_to_api` | Policy → API | many-to-many |
| `service_runs_on_gateway` | Service → Gateway | many-to-many |
| `route_points_to_service` | Route → Service | many-to-one |
| `endpoint_uses_schema` | Endpoint → Schema | many-to-one |
| `agent_uses_model` | Agent → AIModel | many-to-one |
| `plugin_extends_gateway` | Plugin → Gateway | many-to-many |
| `certificate_secures_api` | Certificate → API | many-to-many |
| `team_owns_service` | Team → Service | one-to-many |
| `request_hits_endpoint` | Request → Endpoint | many-to-one |
| `request_from_consumer` | Request → Consumer | many-to-one |

### 18.3 Action Type Mapping

| Palantir Action | FlexGateway Action | Parameters | Side Effects |
|---|---|---|---|
| Action Type | **DeployAPI** | api, version, environment, strategy | Webhook to CI/CD, Slack notification |
| Action Type | **ApplyPolicy** | policy, target (endpoint/api), priority | Update gateway config, log change |
| Action Type | **RotateKey** | consumer, key_type | Invalidate old key, notify consumer |
| Action Type | **ScaleService** | service, replicas, reason | K8s HPA update, cost recalculation |
| Action Type | **RouteTraffic** | route, weight_map, strategy | Gateway config update, canary metrics |
| Action Type | **BlockConsumer** | consumer, reason, duration | Update rate limiter, alert team |
| Action Type | **CreateAPI** | name, spec, team, policies[] | Register in gateway, create routes |
| Action Type | **RenewCertificate** | certificate, force | Cert-manager trigger, DNS update |
| Action Type | **EnablePlugin** | plugin, gateway, config | Hot-reload gateway, health check |
| Action Type | **ReconcileState** | object_type, drift_report | Auto-fix drift, audit log |

### 18.4 Interface Mapping

| Interface | Properties | Implementing Types | Reusable Widget |
|---|---|---|---|
| `Monitorable` | metrics_endpoint, latency_p99, error_rate, throughput | API, Service, Endpoint, AIModel, Plugin, Gateway | Metrics Dashboard |
| `Securable` | security_policies[], auth_method, tls_enabled | API, Endpoint, Route, Consumer, Gateway | Security Posture Widget |
| `Billable` | cost_per_call, total_cost_30d, billing_account | API, AIModel, Plugin, Consumer | Cost Dashboard |
| `Deployable` | version, environment, replicas, health, image | Service, Plugin, AIModel, Gateway | Deployment Status Widget |
| `Versionable` | version, changelog, prev_version, deprecation_date | API, Plugin, Policy, Schema | Version History Widget |
| `Ownable` | owner_team, owner_user, contact_channel, sla_tier | API, Service, Consumer, Plugin | Ownership Widget |
| `Alertable` | alert_rules[], notification_channels[], severity | API, Service, Endpoint, Gateway | Alert Configuration Widget |
| `Configurable` | config_schema, config_json, config_source | Plugin, Policy, Route, Gateway | Configuration Editor Widget |

### 18.5 Object Set Examples (Queries)

```
"All APIs owned by Team Alpha"
→ API.where(owner_team == "alpha")

"All endpoints with no rate limit policy"
→ Endpoint.where(NOT exists(Policy.where(type == "rate_limit").linkedTo(this)))

"All AI models over budget this month"
→ AIModel.where(total_cost_30d > cost_budget)

"Slowest endpoints across all services"
→ Endpoint.orderBy(latency_p99, desc).limit(10)

"Consumers exceeding their rate limit"
→ Consumer.where(request_rate > rate_limit)

"Services with expiring certificates (< 7 days)"
→ Service.linkedTo(Certificate.where(expiry < now() + 7d))

"All objects implementing Monitorable with error_rate > 5%"
→ Monitorable.where(error_rate > 0.05)
```

---

## 19. Technical Implementation in Go

### 19.1 Recommended Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Go Applications                       │
│           Dashboard │ CLI │ Plugins │ AI Agent           │
├─────────────────────────────────────────────────────────┤
│                  Generated Go SDK                        │
│        Type-safe objects, links, actions, queries         │
├─────────────────────────────────────────────────────────┤
│                 Ontology Engine (Go)                      │
│    Schema Registry │ Object Service │ Action Service      │
│    Query Engine │ Link Resolver │ Event Bus               │
├─────────────────────────────────────────────────────────┤
│              Storage Layer (Hybrid)                       │
│   PostgreSQL (objects + properties)                       │
│   + OpenFGA (authorization)                              │
│   + Elasticsearch/Meilisearch (search + aggregation)     │
│   + NATS/Kafka (event streaming)                         │
│   + Redis (caching + real-time state)                    │
├─────────────────────────────────────────────────────────┤
│             Infrastructure                               │
│   Kubernetes │ Envoy │ Prometheus │ Grafana               │
└─────────────────────────────────────────────────────────┘
```

### 19.2 Why This Stack

**PostgreSQL** as the primary object store:
- JSONB columns for flexible properties
- Foreign keys for link types (one-to-many)
- Junction tables for many-to-many links
- Window functions for analytics
- pg_trgm for text search
- Full ACID transactions for actions
- Battle-tested, scales to billions of rows with proper indexing

**OpenFGA** for authorization:
- Written in Go, embeddable as a library
- Relationship-based access control (Zanzibar model)
- 1M RPS, 100B relationships
- Perfect for ontology permission propagation
- "Can user X deploy API Y?" → check(user:X, deployer, api:Y)

**Elasticsearch/Meilisearch** for search and aggregation:
- Full-text search across all object properties
- Aggregation queries for dashboards
- Vector search for semantic queries (AI grounding)
- Real-time indexing via change data capture

**NATS** for event streaming:
- Lightweight, Go-native
- Object change events → subscribers (UI, AI, reconciler)
- Action events → audit log
- Traffic events → ontology population pipeline

### 19.3 Schema-as-Code

```go
// Object type definition
type APIObjectType struct {
    ontology.ObjectType
    Name        ontology.StringProperty    `json:"name" pk:"true"`
    Version     ontology.StringProperty    `json:"version"`
    Protocol    ontology.EnumProperty      `json:"protocol" enum:"rest,grpc,graphql"`
    Status      ontology.EnumProperty      `json:"status" enum:"active,deprecated,draft"`
    LatencyP99  ontology.Float64Property   `json:"latency_p99"`
    ErrorRate   ontology.Float64Property   `json:"error_rate"`
    OwnerTeam   ontology.StringProperty    `json:"owner_team"`
    OpenAPISpec ontology.StringProperty    `json:"openapi_spec"`
}

// Interface definition
type Monitorable interface {
    ontology.Interface
    GetMetricsEndpoint() string
    GetLatencyP99() float64
    GetErrorRate() float64
    GetThroughput() float64
}

// Link type definition
type APIBelongsToService struct {
    ontology.LinkType
    From ontology.Ref[APIObjectType]
    To   ontology.Ref[ServiceObjectType]
    Cardinality ontology.ManyToOne
}

// Action type definition
type DeployAPIAction struct {
    ontology.ActionType
    API         ontology.Param[string]    `required:"true"`
    Version     ontology.Param[string]    `required:"true"`
    Environment ontology.Param[string]    `required:"true" enum:"dev,staging,prod"`
    Strategy    ontology.Param[string]    `default:"rolling" enum:"rolling,canary,blue-green"`
}

func (a *DeployAPIAction) Execute(ctx context.Context) error {
    // Function-backed action logic
    api := ctx.Ontology().Get[APIObjectType](a.API.Value())
    api.Version.Set(a.Version.Value())
    api.Status.Set("deploying")
    ctx.Ontology().Save(api)

    // Side effect: notify
    ctx.Notify(api.OwnerTeam.Value(), "Deploying %s v%s to %s",
        api.Name.Value(), a.Version.Value(), a.Environment.Value())

    return nil
}
```

### 19.4 Auto-Population from Gateway Traffic

```go
// Traffic observer watches Envoy access logs
type TrafficObserver struct {
    ontology *OntologyEngine
    stream   nats.Subscription
}

func (t *TrafficObserver) OnAccessLog(log *envoy.AccessLog) {
    // Extract or create endpoint object
    endpoint, created := t.ontology.GetOrCreate[EndpointObjectType](
        EndpointKey{Path: log.Path, Method: log.Method},
    )

    if created {
        // Auto-discover: link to service
        service := t.ontology.FindOrCreate[ServiceObjectType](
            ServiceKey{Name: log.UpstreamCluster},
        )
        t.ontology.Link(endpoint, service, &EndpointBelongsToService{})

        // Apply default policies
        t.ontology.ExecuteAction(&ApplyDefaultPolicies{
            Endpoint: endpoint.ID(),
        })
    }

    // Update metrics (time-series property)
    endpoint.LatencyP99.Record(log.Timestamp, log.Duration)
    endpoint.ErrorRate.Record(log.Timestamp, boolToFloat(log.StatusCode >= 500))
    t.ontology.Save(endpoint)
}
```

### 19.5 Natural Language Queries via Graph RAG

```go
// AI agent queries the ontology via natural language
type OntologyAgent struct {
    llm      LLMClient
    ontology *OntologyEngine
    tools    []AgentTool
}

func (a *OntologyAgent) Query(ctx context.Context, question string) (*Response, error) {
    // Step 1: LLM translates question to ontology query
    ontologyQuery, err := a.llm.Translate(ctx, question, a.ontology.Schema())
    // "What APIs are over their SLA budget?"
    // → API.where(latency_p99 > sla_target).linkedTo(Team)

    // Step 2: Execute against ontology (respecting user permissions)
    results, err := a.ontology.Query(ctx, ontologyQuery)

    // Step 3: LLM generates human-readable response grounded in results
    response, err := a.llm.Respond(ctx, question, results)

    return response, nil
}
```

### 19.6 Plugin SDK (OSDK Equivalent)

```go
// Plugin interacts with ontology through generated SDK
type MyPlugin struct {
    flex.Plugin
}

func (p *MyPlugin) OnRequest(ctx flex.Context, req *flex.Request) {
    // Query ontology for the endpoint's policies
    endpoint := ctx.Ontology().Get[Endpoint](req.Path, req.Method)
    policies := endpoint.LinkedTo[Policy]()

    for _, policy := range policies {
        if policy.Type.Value() == "rate_limit" {
            consumer := ctx.Consumer()
            if consumer.RequestRate() > policy.Config().MaxRate {
                ctx.Reject(429, "Rate limit exceeded")
                return
            }
        }
    }

    ctx.Forward(req)
}
```

---

## 20. Key Architectural Decisions

### 20.1 Decisions for FlexGateway Based on Palantir Research

**Decision 1: Ontology-First Architecture**
Everything is an ontology object. No separate config files, no separate databases for different concerns. The ontology IS the config, the catalog, the monitor, and the policy store.

**Decision 2: Hybrid Storage (PostgreSQL + Search + Graph Auth)**
Don't build a custom graph database. Use PostgreSQL for reliable object storage, Elasticsearch for search/aggregation, and OpenFGA for authorization. This gives us Palantir-like capabilities with proven open-source components.

**Decision 3: Actions as the Only Write Path**
All mutations go through Actions. This gives us: validation, permissions, audit logging, side effects, and undo/revert — for free. No backdoor writes.

**Decision 4: Traffic-Driven Auto-Population**
The ontology populates itself from gateway traffic. When a new endpoint appears, it becomes an object automatically. When a new consumer authenticates, they become an object. The "invisible" ontology.

**Decision 5: Interfaces for Cross-Cutting Concerns**
Monitorable, Securable, Billable, Deployable — these interfaces let us build reusable UI widgets and AI agent tools that work across all object types.

**Decision 6: AI-Native from Day One**
The ontology is designed to be queryable by LLMs. Every object has semantic meaning. Every action is an AI tool. Every permission is enforceable on AI agents.

**Decision 7: Generated SDK**
The Go SDK is generated from the ontology schema. Plugins get type-safe access to objects, links, and actions. Schema changes automatically update the SDK.

**Decision 8: Event-Driven Architecture**
Every ontology change emits an event. The UI subscribes. The AI subscribes. The reconciler subscribes. The audit log subscribes. This is how Palantir keeps everything in sync.

**Decision 9: Self-Healing Reconciliation**
The ontology stores desired state. K8s stores actual state. A reconciliation loop continuously compares them and takes corrective action. This is Apollo's pattern applied to API management.

**Decision 10: Security via OpenFGA**
Palantir's security model (mandatory + discretionary + object-level) maps to OpenFGA's relationship-based access control. Permission propagation through links is a natural fit for the tuple model.

### 20.2 What Palantir Gets Right That We Must Replicate

1. **Single semantic model** — one ontology, many applications, many personas
2. **AI grounded in reality** — LLMs see real objects, not hallucinated data
3. **Actions with guardrails** — every change is validated, permitted, and logged
4. **Self-populating** — the ontology fills itself from data pipelines (for us: traffic)
5. **Interfaces for polymorphism** — build once, use everywhere
6. **Security propagation** — permissions follow the data, not the application
7. **Developer SDK** — type-safe programmatic access to the entire ontology
8. **Operations platform** — the ontology doesn't just describe; it drives actual deployments

### 20.3 What We Do Differently

1. **Go instead of Java/TypeScript** — better for infrastructure software, single binary
2. **Open source from day one** — Palantir is proprietary; we're open
3. **API management domain** — we model APIs, not generic enterprise data
4. **Traffic as primary data source** — Palantir ingests from enterprise systems; we ingest from gateway traffic
5. **Plugin architecture** — Palantir has Functions; we have WASM/Go plugins
6. **Kubernetes-native** — CRDs + Operators instead of Palantir's custom infrastructure
7. **OpenFGA instead of custom auth** — proven authorization at scale

---

## Appendix A: Full Palantir Platform Documentation Map

### Official Documentation URLs

- Ontology Overview: https://www.palantir.com/docs/foundry/ontology/overview/
- Core Concepts: https://www.palantir.com/docs/foundry/ontology/core-concepts
- Object Types: https://www.palantir.com/docs/foundry/object-link-types/object-types-overview
- Link Types: https://www.palantir.com/docs/foundry/object-link-types/link-types-overview
- Action Types: https://www.palantir.com/docs/foundry/action-types/overview
- Functions: https://www.palantir.com/docs/foundry/functions/
- Interfaces: https://www.palantir.com/docs/foundry/ontology/interfaces-overview
- OSDK: https://www.palantir.com/docs/foundry/ontology-sdk/overview
- Backend Architecture: https://www.palantir.com/docs/foundry/object-backend/overview
- Security: https://www.palantir.com/docs/foundry/security/overview
- Object Permissioning: https://www.palantir.com/docs/foundry/object-permissioning/overview
- AIP Overview: https://www.palantir.com/docs/foundry/aip/overview
- AIP Features: https://www.palantir.com/docs/foundry/aip/aip-features
- Agent Studio: https://www.palantir.com/docs/foundry/agent-studio/overview
- AIP Logic: https://www.palantir.com/docs/foundry/logic/overview
- Pipeline Builder: https://www.palantir.com/docs/foundry/pipeline-builder/overview
- Data Integration: https://www.palantir.com/docs/foundry/data-integration/overview
- Architecture Center: https://www.palantir.com/docs/foundry/architecture-center/overview/
- Platform Summary: https://www.palantir.com/docs/foundry/getting-started/foundry-platform-summary-llm
- App Building: https://www.palantir.com/docs/foundry/app-building/overview
- Ontology Platform: https://www.palantir.com/platforms/ontology/
- AIP Platform: https://www.palantir.com/platforms/aip/
- Apollo Platform: https://www.palantir.com/platforms/apollo/
- Apollo Product: https://www.palantir.com/platforms/apollo/product/
- Rubix Platform: https://www.palantir.com/rubix/
- OSDK TypeScript (GitHub): https://github.com/palantir/osdk-ts

### Open Source References

- LinkedIn DataHub: https://datahub.io / https://github.com/datahub-project/datahub
- Apache Atlas: https://atlas.apache.org/
- Spotify Backstage: https://backstage.io/
- Backstage System Model: https://backstage.io/docs/features/software-catalog/system-model/
- TypeDB: https://typedb.com/
- TypeDB Agents + Ontologies: https://typedb.com/blog/why-agents-need-ontologies
- Dgraph: https://github.com/dgraph-io/dgraph
- Cayley: https://github.com/cayleygraph/cayley
- Ent (Go): https://entgo.io/
- OpenFGA: https://openfga.dev/
- OpenFGA GitHub: https://github.com/openfga

### External Analysis

- Palantir Ontology (Cognizant): https://www.cognizant.com/us/en/the-power-of-ontology-in-palantir-foundry
- Engineering Perspective (DEV.to): https://dev.to/s3atoshi_leading_ai/palantirs-secret-weapon-isnt-ai-its-ontology-heres-why-engineers-should-care-kk8
- DataHub Architectures: https://www.linkedin.com/blog/engineering/data-management/datahub-popular-metadata-architectures-explained
- Open Source Data Governance Comparison: https://thedataguy.pro/blog/2025/08/open-source-data-governance-frameworks/
