# Phase 4: GitOps & Declarative (v0.3.0)

<domain>
fgctl plan (Terraform-style plan before apply), GitOps workflow documentation, K8s CRDs for platform resources, drift detection, Terraform provider scaffold.
</domain>

<decisions>
- GIT-4.1: fgctl plan — show what would change without applying (diff + confirmation)
- GIT-4.2: GitOps guide doc (ArgoCD/Flux sync pattern with fgctl export as source)
- GIT-4.3: K8s CRDs for FlexGateway resources (FlexRoute, FlexConsumer, FlexPlugin)
- GIT-4.4: Drift detection — compare live config vs git-tracked YAML, alert on divergence
- GIT-4.5: Terraform provider scaffold (types + CRUD stubs from OpenAPI spec)
</decisions>
