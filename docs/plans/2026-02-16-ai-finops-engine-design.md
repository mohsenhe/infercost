# AI FinOps Engine — Design Document

**Date:** 2026-02-16
**Author:** Mohsen Heshmati
**Status:** Approved

## Problem

Organizations running AI workloads on Kubernetes have no visibility into where their GPU and LLM API spend goes. Finance sees a $60K AWS bill. Engineering says "it's the models." Nobody knows which team, model, experiment, or inference endpoint is burning money — or whether they could cut 30% by tuning batch sizes, switching providers, or scheduling to off-peak GPU availability.

Key data points:
- Average monthly AI spend per organization: ~$63K (2024), projected $85K+ (2025)
- Global GPU utilization: 5-15% (NVIDIA data)
- 94% of IT leaders struggle to optimize cloud costs (IDC)
- No shared unit-economics metrics exist between engineering and finance for AI workloads (FinOps Foundation)

## Product

**One-liner:** Real-time cost attribution and optimization for AI/GPU workloads on Kubernetes.

**Target customer:** Mid-market AI/ML teams (50-500 engineers) spending $20K-$200K/month on GPU compute + LLM API calls.

Segments:
- AI startups running training jobs and inference endpoints on EKS/GKE
- Enterprise ML teams using LLMs across OpenAI, Anthropic, Cohere, self-hosted models
- MLOps teams managing mixed GPU workloads (training + fine-tuning + inference)

**Core value prop:**
- See exactly which team/model/experiment costs what — down to per-inference granularity
- Get actionable optimization recommendations (right-size GPUs, batch inference, switch providers)
- Projected savings: 20-40% reduction in AI infrastructure costs

## Pricing

| Tier | Price | Monitored Spend | Features |
|------|-------|-----------------|----------|
| Free | $0 | Up to $5K/month | Basic dashboards, 7-day retention |
| Pro | $500/month | Up to $50K | Full attribution, optimization recs, 90-day retention |
| Enterprise | $2K-5K/month | Unlimited | Custom integrations, dedicated support, 1-year retention |

## Architecture

Three-layer architecture: in-cluster agent, SaaS control plane, dashboard.

### Layer 1: In-Cluster Agent (DaemonSet + Deployment)

Deployed via Helm chart on the customer's K8s cluster.

Components:
- **GPU Metrics Collector** — Reads NVIDIA DCGM/NVML metrics: GPU utilization, memory usage, power draw, temperature per GPU per pod. Maps GPU usage to K8s workloads via pod labels/annotations.
- **K8s Resource Watcher** — Monitors pod lifecycle, resource requests/limits, namespace/team labels, node costs (spot vs on-demand), scheduling decisions.
- **LLM API Proxy** (V1 stretch / V2) — Transparent proxy for outbound LLM API calls. Counts tokens, tracks provider/model, attributes costs to the calling pod/team. Alternative: SDK instrumentation.

Agent constraints:
- Written in Go for K8s ecosystem compatibility and low overhead
- Target: < 50MB memory, < 0.1 CPU per node
- Telemetry shipped via gRPC (batched, compressed, encrypted with mTLS)

### Layer 2: SaaS Control Plane

- **API Gateway** (Go, Gin/Fiber) — Receives telemetry, authenticates clusters via API key, rate-limits, buffers.
- **Time-Series Storage** (ClickHouse) — Column-oriented storage for cost metrics. Handles cost attribution queries (sum by team, model, time range) at billion-row scale.
- **Analytics Engine** — Cost attribution: maps GPU-hours + LLM tokens to dollar amounts using cloud billing data (AWS Cost Explorer API, GCP Billing Export). Aggregates by team, namespace, model, experiment.
- **Recommendation Engine** (V2) — ML-based optimization: right-size GPU instances, detect batch inference opportunities, identify spot instance candidates, compare providers.

### Layer 3: Dashboard (Next.js + React)

- Real-time cost dashboards with drill-down: cluster -> namespace -> team -> workload -> pod
- GPU utilization heatmap
- Budget alerts and anomaly detection
- Cost allocation reports (exportable CSV)
- Team/namespace cost comparison views

### Data Flow

```
GPU Node (DCGM) ──> Agent (Go) ──gRPC──> API Gateway ──> ClickHouse
K8s API Server ──> Agent (Go) ──┘                           │
Cloud Billing API ──────────────────────> Analytics Engine <──┘
                                               │
                                          Dashboard <── User
```

## Tech Stack

| Component | Technology | Rationale |
|-----------|-----------|-----------|
| Agent | Go | K8s-native, low overhead, gRPC |
| API Gateway | Go (Gin/Fiber) | Same stack as agent, fast |
| Time-series DB | ClickHouse | Purpose-built for analytics queries |
| Backend logic | Go | Consistent stack |
| Dashboard | Next.js + React | Fast to build, SSR |
| Auth | Clerk or Auth0 | Don't build auth |
| Hosting | AWS (EKS) | Dogfood own product |
| CI/CD | GitHub Actions | Standard, free for OSS |
| IaC | Terraform | SR&ED eligible, existing expertise |

## MVP Scope (8-12 Weeks)

MVP proves value by answering: "Where is my AI infrastructure money going?"
Optimization recommendations come in V2 once we have usage data.

### Phase 1: Agent (Weeks 1-4)
- Helm chart installation (`helm install kubecostai`)
- GPU metrics via DCGM exporter integration
- K8s resource monitoring (pod labels, namespace, requests/limits, node type)
- Cloud cost mapping (AWS/GCP pricing APIs for GPU instance types)
- gRPC telemetry shipping (batched, compressed, encrypted)
- Support: EKS + GKE. AKS in V2.

### Phase 2: SaaS Backend (Weeks 2-6)
- API gateway with cluster auth (API key)
- ClickHouse ingestion pipeline
- Cost attribution engine: GPU-hours x instance-cost per namespace/team/workload
- Basic anomaly detection: alert if daily spend > 2x rolling average

### Phase 3: Dashboard (Weeks 4-8)
- Cluster overview: total GPU spend, utilization %, cost trend (7d/30d)
- Drill-down: namespace -> workload -> pod cost breakdown
- GPU utilization heatmap
- Budget alerts
- Team/namespace cost reports (CSV export)

### Phase 4: LLM API Tracking — Stretch Goal (Weeks 6-8)
- SDK-based token counting for OpenAI and Anthropic
- Per-call cost attribution mapped to K8s workloads
- Combined view: GPU compute + LLM API cost per team

### Explicitly NOT in MVP
- ML-based optimization recommendations
- Spot instance scheduling
- Provider comparison engine
- Self-hosted/on-prem SaaS option
- Multi-cloud single-pane-of-glass

## Go-to-Market

**Strategy:** Freemium + open-source agent + community-led growth.

- **Weeks 1-2:** Landing page with waitlist. Start posting in r/mlops, r/kubernetes, CNCF Slack about the problem (build credibility before product).
- **Week 4:** Open-source the agent on GitHub. Builds trust (customers run it on their clusters) and creates community funnel.
- **Week 6:** Invite 5-10 beta users. Free access for feedback.
- **Weeks 8-10:** Launch on Hacker News (Show HN), ProductHunt. Announce pricing.
- **Weeks 10-12:** First paying customers. Target: 3-5 at $500-2K/month.

**Channels:**
- CNCF Slack (#finops, #kubernetes, #observability)
- r/mlops, r/kubernetes, r/devops
- Hacker News
- FinOps Foundation community
- Vancouver/BC DevOps and ML meetups
- GitHub stars and contributor network

## Revenue Projections (Conservative)

| Month | Customers | MRR |
|-------|-----------|-----|
| 3 (launch) | 3-5 beta | $0 |
| 4 | 5-8 | $2.5K-$4K |
| 6 | 10-15 | $7.5K-$15K |
| 12 | 30-50 | $25K-$75K |

## Funding & Tax Credits

**Budget:** $5-25K (lean startup, self-funded)

**SR&ED Tax Credit Recovery:**
Incorporate as a CCPC. All development time qualifies as R&D.
- Federal credit (35% refundable for CCPC): ~$21K on $60K salary
- BC provincial credit (10%): ~$6K
- **Total recovery: ~$27K** — exceeds initial investment

**Additional funding opportunities:**
- NRC IRAP: Up to $500K (60-80% reimbursement) for R&D
- Innovate BC - BC Fast Pilot: Up to $200K for pilot testing
- Innovate BC - Tech Co-op Grants: Up to $20K/year for co-op hires
- New Ventures BC Competition: $250K+ in prizes

## V2 Roadmap (Post-MVP)

1. **Optimization Recommendations Engine** — ML-based suggestions for right-sizing, batching, scheduling
2. **LLM Provider Comparison** — Cost/quality tradeoff analysis across providers
3. **Spot Instance Orchestrator** — Auto-schedule fault-tolerant jobs on spot instances
4. **Multi-Cloud Support** — Unified view across AWS, GCP, Azure
5. **Terraform/IaC Integration** — Embed cost projections in infrastructure planning
6. **Expand to Observability Pipeline** — Leverage telemetry collection layer for adaptive sampling (connects to the OTel pipeline opportunity)

## Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Kubecost (existing player) adds AI-specific features | Medium | High | Differentiate on LLM API tracking, provider comparison, and ML recommendations. Kubecost is general K8s cost, not AI-specific. |
| Slow enterprise sales cycles | High | Medium | Freemium + open-source agent reduces adoption friction. Land with free tier, expand to paid. |
| GPU metrics access varies across cloud providers | Medium | Medium | Start with DCGM (standard). Add provider-specific adapters. |
| ClickHouse operational complexity | Low | Medium | Use ClickHouse Cloud managed service for MVP. Self-host later for margins. |
| Competition from cloud providers (AWS, GCP native tools) | Medium | Medium | Multi-cloud positioning. Cloud providers won't build tools that help you spend less on their platform. |

## Success Criteria

**Month 3:** 5+ beta users actively sending telemetry. Dashboard shows real cost data.
**Month 6:** 10+ paying customers, $7.5K+ MRR. At least one customer reports measurable cost savings.
**Month 12:** 30+ paying customers, $25K+ MRR. Open-source agent has 500+ GitHub stars.
