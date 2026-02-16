import Link from "next/link";

/* ── Pasona-inspired color tokens (used as Tailwind arbitrary values) ──
   Navy heading:  #0E314C    Slate body:  #6084A4
   Green accent:  #44CE6F    Purple accent: #C679E3
   Gradient:      #23BDB8 → #43E794  (135deg)
   Section bg-1:  #F7FAFD   Section bg-2: #F9F6F6
   ─────────────────────────────────────────────────────────────────── */

export default function Home() {
  return (
    <div className="min-h-screen bg-white" style={{ fontFamily: "'Inter', sans-serif" }}>
      {/* ═══════════ HEADER ═══════════ */}
      <header className="sticky top-0 z-50 border-b border-gray-100 bg-white/95 backdrop-blur supports-[backdrop-filter]:bg-white/60">
        <nav className="mx-auto flex max-w-7xl items-center justify-between px-6 py-4 lg:px-8">
          <Link href="/" className="flex items-center gap-2 text-xl font-bold tracking-tight" style={{ color: "#0E314C" }}>
            <span className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-white text-sm font-bold" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>IC</span>
            InferCost
          </Link>
          <div className="hidden items-center gap-8 md:flex">
            <a href="#problem" className="text-sm font-medium hover:opacity-80" style={{ color: "#6084A4" }}>Problem</a>
            <a href="#how-it-works" className="text-sm font-medium hover:opacity-80" style={{ color: "#6084A4" }}>How It Works</a>
            <a href="#architecture" className="text-sm font-medium hover:opacity-80" style={{ color: "#6084A4" }}>Architecture</a>
            <a href="#pricing" className="text-sm font-medium hover:opacity-80" style={{ color: "#6084A4" }}>Pricing</a>
          </div>
          <div className="flex items-center gap-3">
            <Link href="/sign-in" className="rounded px-4 py-2 text-sm font-medium text-white" style={{ backgroundColor: "#C679E3" }}>
              Sign In
            </Link>
            <Link href="/sign-in" className="rounded px-4 py-2 text-sm font-medium text-white" style={{ backgroundColor: "#44CE6F" }}>
              Get Started
            </Link>
          </div>
        </nav>
      </header>

      {/* ═══════════ HERO ═══════════ */}
      <section className="relative overflow-hidden py-24 lg:py-32" style={{ backgroundColor: "#F7FAFD" }}>
        {/* Floating shapes */}
        <div className="pointer-events-none absolute inset-0 overflow-hidden">
          <div className="absolute top-16 left-12 h-3 w-3 rotate-45 opacity-20" style={{ backgroundColor: "#23BDB8" }} />
          <div className="absolute top-32 right-24 h-4 w-4 rounded-full opacity-15" style={{ backgroundColor: "#C679E3" }} />
          <div className="absolute bottom-20 left-1/4 h-3 w-3 opacity-20" style={{ backgroundColor: "#44CE6F", clipPath: "polygon(50% 0%, 0% 100%, 100% 100%)" }} />
          <div className="absolute top-1/2 right-12 h-5 w-5 rotate-12 opacity-10" style={{ backgroundColor: "#23BDB8", borderRadius: "2px" }} />
          <div className="absolute bottom-32 right-1/3 h-3 w-3 rounded-full opacity-15" style={{ backgroundColor: "#43E794" }} />
        </div>

        <div className="mx-auto max-w-7xl px-6 text-center lg:px-8">
          <div className="mx-auto mb-6 inline-block rounded-full px-5 py-1.5 text-sm font-medium text-white" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>
            Open Source GPU Cost Attribution for Kubernetes
          </div>
          <h1 className="mx-auto max-w-4xl text-5xl font-semibold tracking-tight sm:text-6xl" style={{ color: "#0E314C" }}>
            Know where your AI infrastructure money goes
          </h1>
          <p className="mx-auto mt-6 max-w-2xl text-lg leading-8" style={{ color: "#6084A4" }}>
            Organizations spend $60K+/month on GPU compute and LLM APIs with zero visibility
            into which team, model, or experiment is burning money. InferCost fixes that.
          </p>
          <div className="mt-10 flex items-center justify-center gap-4">
            <Link href="/sign-in" className="rounded px-8 py-3.5 text-sm font-semibold uppercase tracking-wide text-white shadow-sm hover:opacity-90" style={{ backgroundColor: "#44CE6F" }}>
              Start Free
            </Link>
            <a href="#how-it-works" className="rounded border-2 px-8 py-3 text-sm font-semibold uppercase tracking-wide hover:opacity-80" style={{ borderColor: "#0E314C", color: "#0E314C" }}>
              Learn More
            </a>
          </div>

          {/* Key Stats */}
          <div className="mx-auto mt-16 grid max-w-3xl grid-cols-3 gap-8">
            {[
              { value: "5-15%", label: "Average GPU utilization globally (NVIDIA)" },
              { value: "$85K+", label: "Avg monthly AI spend per org (2025 projected)" },
              { value: "94%", label: "Of IT leaders struggle to optimize cloud costs" },
            ].map((stat) => (
              <div key={stat.value} className="text-center">
                <p className="text-3xl font-bold" style={{ color: "#44CE6F" }}>{stat.value}</p>
                <p className="mt-1 text-sm" style={{ color: "#6084A4" }}>{stat.label}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════ THE PROBLEM ═══════════ */}
      <section id="problem" className="py-20" style={{ backgroundColor: "#FFFFFF" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <SectionTitle
            title="The $85K/Month Black Box"
            subtitle="Finance sees a massive cloud bill. Engineering says &ldquo;it&rsquo;s the models.&rdquo; Nobody knows the truth."
          />

          <div className="mx-auto mt-16 grid max-w-5xl gap-8 lg:grid-cols-2">
            {/* Before */}
            <div className="rounded-lg border-2 bg-white p-8 shadow-sm" style={{ borderColor: "rgba(247,138,203,0.4)" }}>
              <div className="mb-5 inline-block rounded-full px-4 py-1 text-sm font-semibold text-white" style={{ backgroundColor: "#C679E3" }}>
                Without InferCost
              </div>
              <ul className="space-y-4" style={{ color: "#6084A4" }}>
                {[
                  ["No cost attribution", "\u201CGPU spend: $63K\u201D with no breakdown by team, model, or experiment"],
                  ["Idle GPUs everywhere", "Paying for A100s running at 8% utilization while training jobs queue"],
                  ["Finger-pointing", "Finance blames engineering, engineering blames the models, nobody has data"],
                  ["No shared metrics", "Engineering and finance speak different languages about AI costs"],
                  ["LLM API sprawl", "Teams calling OpenAI, Anthropic, Cohere with no tracking of token costs per workload"],
                ].map(([title, desc]) => (
                  <li key={title} className="flex gap-3">
                    <span className="mt-0.5 text-lg" style={{ color: "#C679E3" }}>&times;</span>
                    <span><strong style={{ color: "#0E314C" }}>{title}</strong> &mdash; {desc}</span>
                  </li>
                ))}
              </ul>
            </div>

            {/* After */}
            <div className="rounded-lg border-2 bg-white p-8 shadow-sm" style={{ borderColor: "rgba(68,206,111,0.4)" }}>
              <div className="mb-5 inline-block rounded-full px-4 py-1 text-sm font-semibold text-white" style={{ backgroundColor: "#44CE6F" }}>
                With InferCost
              </div>
              <ul className="space-y-4" style={{ color: "#6084A4" }}>
                {[
                  ["Per-team, per-model cost", "Know that Team Alpha\u2019s LLaMA fine-tuning costs $4,200/week on 3 A100s"],
                  ["GPU utilization heatmaps", "See which GPUs are idle, right-size instantly, save 20\u201340%"],
                  ["Shared dashboard", "Finance and engineering see the same numbers in real-time"],
                  ["Unit economics", "Cost-per-inference, cost-per-training-run, cost-per-experiment"],
                  ["Budget alerts", "Get notified when daily spend exceeds 2x your rolling average"],
                ].map(([title, desc]) => (
                  <li key={title} className="flex gap-3">
                    <span className="mt-0.5 text-lg" style={{ color: "#44CE6F" }}>&check;</span>
                    <span><strong style={{ color: "#0E314C" }}>{title}</strong> &mdash; {desc}</span>
                  </li>
                ))}
              </ul>
            </div>
          </div>
        </div>
      </section>

      {/* ═══════════ HOW IT WORKS ═══════════ */}
      <section id="how-it-works" className="py-20" style={{ backgroundColor: "#F7FAFD" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <SectionTitle
            title="How InferCost Works"
            subtitle="Three simple steps. Five minutes to deploy. Instant cost visibility."
          />

          <div className="mx-auto mt-16 max-w-5xl">
            {/* Step 1 */}
            <div className="relative flex gap-8 pb-16">
              <div className="flex flex-col items-center">
                <div className="flex h-14 w-14 items-center justify-center rounded-full text-lg font-bold text-white" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>1</div>
                <div className="mt-2 h-full w-0.5" style={{ backgroundColor: "#CDF1D8" }} />
              </div>
              <div className="pt-2 pb-8">
                <h3 className="text-xl font-semibold" style={{ color: "#0E314C" }}>Deploy the Agent (2 minutes)</h3>
                <p className="mt-3 leading-7" style={{ color: "#6084A4" }}>
                  Install a lightweight Go-based agent on your Kubernetes cluster via Helm. The agent runs as a
                  <strong> DaemonSet</strong> — one small pod per node — using less than 50MB memory and 0.1 CPU.
                  No code changes required.
                </p>
                <div className="mt-4 overflow-hidden rounded-lg" style={{ backgroundColor: "#0E314C" }}>
                  <div className="p-4">
                    <code className="text-sm" style={{ color: "#43E794" }}>
                      $ helm install infercost infercost/agent \<br />
                      &nbsp;&nbsp;--set apiKey=YOUR_KEY \<br />
                      &nbsp;&nbsp;--set clusterName=prod-gpu-cluster
                    </code>
                  </div>
                </div>
                <p className="mt-4 text-sm leading-6" style={{ color: "#6084A4" }}>
                  The agent does three things: <strong style={{ color: "#0E314C" }}>(a)</strong> reads GPU metrics from NVIDIA DCGM/NVML —
                  utilization, memory, power draw, temperature per GPU per pod; <strong style={{ color: "#0E314C" }}>(b)</strong> watches the
                  Kubernetes API for pod lifecycle, resource requests/limits, namespace and team labels, node types;{" "}
                  <strong style={{ color: "#0E314C" }}>(c)</strong> ships compressed telemetry to our SaaS via encrypted gRPC.
                </p>
              </div>
            </div>

            {/* Step 2 */}
            <div className="relative flex gap-8 pb-16">
              <div className="flex flex-col items-center">
                <div className="flex h-14 w-14 items-center justify-center rounded-full text-lg font-bold text-white" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>2</div>
                <div className="mt-2 h-full w-0.5" style={{ backgroundColor: "#CDF1D8" }} />
              </div>
              <div className="pt-2 pb-8">
                <h3 className="text-xl font-semibold" style={{ color: "#0E314C" }}>We Crunch the Numbers (automatic)</h3>
                <p className="mt-3 leading-7" style={{ color: "#6084A4" }}>
                  Our analytics engine combines three data sources to compute real dollar costs:
                </p>
                <div className="mt-4 grid gap-4 sm:grid-cols-3">
                  {[
                    { icon: "GPU", title: "GPU Telemetry", desc: "Hours of GPU time per pod, utilization %, memory usage, power draw", color: "#CDF1D8" },
                    { icon: "K8s", title: "K8s Metadata", desc: "Namespace, team labels, node instance type, spot vs on-demand pricing", color: "#EDC3FC" },
                    { icon: "$", title: "Cloud Billing", desc: "AWS/GCP pricing APIs for exact GPU instance costs per hour", color: "rgba(247,138,203,0.3)" },
                  ].map((item) => (
                    <div key={item.title} className="rounded-lg border border-gray-100 bg-white p-4">
                      <div className="mb-2 inline-flex h-10 w-10 items-center justify-center rounded-full text-sm font-bold" style={{ backgroundColor: item.color, color: "#0E314C" }}>
                        {item.icon}
                      </div>
                      <p className="font-semibold text-sm" style={{ color: "#0E314C" }}>{item.title}</p>
                      <p className="mt-1 text-xs" style={{ color: "#6084A4" }}>{item.desc}</p>
                    </div>
                  ))}
                </div>
                <p className="mt-4 text-sm leading-6" style={{ color: "#6084A4" }}>
                  The formula: <strong style={{ color: "#0E314C" }}>GPU-hours &times; instance-cost-per-hour = dollar cost</strong>, broken down by
                  namespace, team, workload, and pod. Stored in ClickHouse for sub-second queries across billions of data points.
                </p>
              </div>
            </div>

            {/* Step 3 */}
            <div className="relative flex gap-8">
              <div className="flex flex-col items-center">
                <div className="flex h-14 w-14 items-center justify-center rounded-full text-lg font-bold text-white" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>3</div>
              </div>
              <div className="pt-2">
                <h3 className="text-xl font-semibold" style={{ color: "#0E314C" }}>See Costs, Take Action (real-time)</h3>
                <p className="mt-3 leading-7" style={{ color: "#6084A4" }}>
                  Open the dashboard and see exactly where every dollar goes. Drill down from cluster to
                  namespace to team to individual pod.
                </p>
                <div className="mt-4 grid gap-4 sm:grid-cols-2">
                  {[
                    { title: "Cost Drill-Down", desc: "Cluster \u2192 Namespace \u2192 Team \u2192 Workload \u2192 Pod" },
                    { title: "GPU Utilization Heatmap", desc: "Real-time view of every GPU. Spot idle resources." },
                    { title: "Budget Alerts", desc: "Automatic alerts when spend exceeds 2x rolling average." },
                    { title: "CSV Export", desc: "Cost allocation reports for finance reviews and chargebacks." },
                  ].map((item) => (
                    <div key={item.title} className="rounded-lg border border-gray-100 bg-white p-4">
                      <p className="font-semibold text-sm" style={{ color: "#0E314C" }}>{item.title}</p>
                      <p className="mt-1 text-xs" style={{ color: "#6084A4" }}>{item.desc}</p>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ═══════════ ARCHITECTURE ═══════════ */}
      <section id="architecture" className="py-20" style={{ backgroundColor: "#F9F6F6" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <SectionTitle
            title="Architecture"
            subtitle="Three layers. Minimal footprint. Production-grade telemetry pipeline."
          />

          {/* ── Visual Architecture Diagram ── */}
          <div className="mx-auto mt-12 max-w-5xl">
            <div className="relative rounded-2xl bg-white p-6 shadow-sm sm:p-10" style={{ border: "1px solid #e8edf2" }}>
              <div className="grid gap-6 lg:grid-cols-[1fr_auto_1fr]">

                {/* LEFT: Your Kubernetes Cluster */}
                <div className="rounded-xl p-5" style={{ backgroundColor: "#F7FAFD", border: "2px dashed #23BDB8" }}>
                  <p className="mb-4 text-center text-xs font-bold uppercase tracking-widest" style={{ color: "#23BDB8" }}>
                    Your Kubernetes Cluster
                  </p>
                  <div className="space-y-3">
                    <ArchBox color="#CDF1D8" borderColor="#44CE6F" title="InferCost Agent" subtitle="DaemonSet — 1 per GPU node">
                      <ul className="mt-1.5 space-y-0.5 text-xs" style={{ color: "#6084A4" }}>
                        <li>&bull; DCGM Metrics Collector</li>
                        <li>&bull; K8s Pod/Node Watcher</li>
                        <li>&bull; Telemetry Shipper</li>
                      </ul>
                    </ArchBox>
                    <ArchBox color="#EDC3FC" borderColor="#C679E3" title="NVIDIA DCGM Exporter" subtitle="GPU utilization, memory, power, temp" />
                    <ArchBox color="rgba(247,138,203,0.2)" borderColor="#F78ACB" title="K8s API Server" subtitle="Pod lifecycle, labels, node types" />
                  </div>
                </div>

                {/* CENTER: Arrow */}
                <div className="flex items-center justify-center lg:flex-col">
                  {/* Horizontal arrow on lg, vertical otherwise */}
                  <div className="hidden lg:flex lg:flex-col lg:items-center lg:gap-1">
                    <p className="text-xs font-bold uppercase tracking-wider" style={{ color: "#23BDB8" }}>gRPC</p>
                    <div className="h-32 w-0.5" style={{ background: "linear-gradient(180deg, #23BDB8, #43E794)" }} />
                    <svg width="16" height="12" viewBox="0 0 16 12" fill="none">
                      <path d="M8 12L0 0h16L8 12z" fill="#43E794" />
                    </svg>
                    <p className="text-xs font-medium" style={{ color: "#6084A4" }}>mTLS encrypted</p>
                  </div>
                  <div className="flex items-center gap-1 lg:hidden">
                    <p className="text-xs font-bold" style={{ color: "#23BDB8" }}>gRPC &middot; mTLS</p>
                    <div className="h-0.5 w-16" style={{ background: "linear-gradient(90deg, #23BDB8, #43E794)" }} />
                    <svg width="12" height="16" viewBox="0 0 12 16" fill="none">
                      <path d="M12 8L0 0v16l12-8z" fill="#43E794" />
                    </svg>
                  </div>
                </div>

                {/* RIGHT: InferCost SaaS */}
                <div className="rounded-xl p-5" style={{ backgroundColor: "#F7FAFD", border: "2px dashed #C679E3" }}>
                  <p className="mb-4 text-center text-xs font-bold uppercase tracking-widest" style={{ color: "#C679E3" }}>
                    InferCost SaaS
                  </p>
                  <div className="space-y-3">
                    <ArchBox color="#CDF1D8" borderColor="#44CE6F" title="API Gateway" subtitle="Go — receives & authenticates telemetry" />
                    <div className="flex items-center justify-center">
                      <svg width="2" height="20" viewBox="0 0 2 20" fill="none"><rect width="2" height="20" fill="#CDF1D8" /></svg>
                    </div>
                    <ArchBox color="#EDC3FC" borderColor="#C679E3" title="ClickHouse" subtitle="Column-oriented analytics, billions of rows" />
                    <div className="flex items-center justify-center">
                      <svg width="2" height="20" viewBox="0 0 2 20" fill="none"><rect width="2" height="20" fill="#EDC3FC" /></svg>
                    </div>
                    <ArchBox color="rgba(247,138,203,0.2)" borderColor="#F78ACB" title="Analytics Engine" subtitle="GPU-hours × pricing = dollar cost">
                      <div className="mt-1 flex items-center gap-1">
                        <span className="inline-block rounded bg-white px-1.5 py-0.5 text-[10px] font-medium" style={{ color: "#6084A4", border: "1px solid #e8edf2" }}>AWS</span>
                        <span className="inline-block rounded bg-white px-1.5 py-0.5 text-[10px] font-medium" style={{ color: "#6084A4", border: "1px solid #e8edf2" }}>GCP</span>
                        <span className="text-[10px]" style={{ color: "#6084A4" }}>Billing APIs</span>
                      </div>
                    </ArchBox>
                    <div className="flex items-center justify-center">
                      <svg width="2" height="20" viewBox="0 0 2 20" fill="none"><rect width="2" height="20" fill="rgba(247,138,203,0.3)" /></svg>
                    </div>
                    <ArchBox color="rgba(35,189,184,0.15)" borderColor="#23BDB8" title="Dashboard" subtitle="Next.js — real-time cost visibility">
                      <p className="mt-1 text-[10px]" style={{ color: "#6084A4" }}>Drill-down &bull; Heatmaps &bull; Alerts &bull; Export</p>
                    </ArchBox>
                  </div>
                </div>
              </div>

              {/* Data flow label */}
              <div className="mt-6 flex items-center justify-center gap-2">
                <div className="h-0.5 w-8" style={{ background: "linear-gradient(90deg, #23BDB8, #43E794)" }} />
                <p className="text-xs font-medium" style={{ color: "#6084A4" }}>GPU silicon to dollar amounts in under 30 seconds</p>
                <div className="h-0.5 w-8" style={{ background: "linear-gradient(90deg, #43E794, #23BDB8)" }} />
              </div>
            </div>
          </div>

          {/* Layer Details */}
          <div className="mx-auto mt-12 grid max-w-5xl gap-8 lg:grid-cols-3">
            {[
              {
                badge: "Layer 1: Agent",
                badgeColor: "#CDF1D8",
                badgeText: "#0E314C",
                title: "In-Cluster Agent",
                desc: "Written in Go for K8s ecosystem compatibility. Runs as a DaemonSet on every GPU node. Reads NVIDIA DCGM metrics, watches K8s pod/node lifecycle, and ships batched, compressed telemetry via gRPC with mTLS encryption.",
                footnote: "Target: <50MB memory, <0.1 CPU per node",
              },
              {
                badge: "Layer 2: Backend",
                badgeColor: "#EDC3FC",
                badgeText: "#0E314C",
                title: "SaaS Control Plane",
                desc: "Go-based API gateway receives telemetry, authenticates clusters, and stores data in ClickHouse — a column-oriented database purpose-built for analytics at billion-row scale. The analytics engine maps GPU-hours to dollar amounts using cloud billing data.",
                footnote: "Sub-second queries across billions of data points",
              },
              {
                badge: "Layer 3: Dashboard",
                badgeColor: "rgba(35,189,184,0.2)",
                badgeText: "#0E314C",
                title: "Real-Time Dashboard",
                desc: "Built with Next.js and React. Real-time cost dashboards with drill-down: cluster \u2192 namespace \u2192 team \u2192 workload \u2192 pod. GPU utilization heatmaps, budget alerts, cost trends, and exportable CSV reports.",
                footnote: "SSR for fast initial load, real-time updates",
              },
            ].map((layer) => (
              <div key={layer.title} className="rounded-lg bg-white p-6 shadow-sm" style={{ border: "1px solid #e8edf2" }}>
                <div className="mb-3 inline-block rounded-full px-3 py-1 text-xs font-semibold" style={{ backgroundColor: layer.badgeColor, color: layer.badgeText }}>
                  {layer.badge}
                </div>
                <h3 className="text-lg font-semibold" style={{ color: "#0E314C" }}>{layer.title}</h3>
                <p className="mt-2 text-sm leading-6" style={{ color: "#6084A4" }}>{layer.desc}</p>
                <p className="mt-3 text-xs" style={{ color: "#6084A4", opacity: 0.7 }}>{layer.footnote}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════ DATA PIPELINE ═══════════ */}
      <section className="py-20" style={{ backgroundColor: "#FFFFFF" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <SectionTitle
            title="The Data Pipeline"
            subtitle="From GPU silicon to dollar amounts in under 30 seconds."
          />

          <div className="mx-auto mt-12 max-w-4xl space-y-0">
            {[
              { step: "GPU Silicon", detail: "NVIDIA GPUs expose real-time metrics via DCGM: utilization %, memory used/free, power draw in watts, temperature. Each metric is tagged with a unique GPU UUID.", arrow: true },
              { step: "DCGM Exporter", detail: "Standard NVIDIA component that scrapes GPU metrics and exposes them as Prometheus-format metrics. No custom drivers or kernel modules needed.", arrow: true },
              { step: "InferCost Agent", detail: "Correlates GPU metrics with K8s metadata: which pod uses which GPU, what namespace, what team label, spot or on-demand? Batches and compresses data.", arrow: true },
              { step: "gRPC Transport", detail: "Telemetry shipped via gRPC with Protocol Buffers and mutual TLS. Efficient binary protocol — typically 10x smaller than JSON over HTTP.", arrow: true },
              { step: "ClickHouse Storage", detail: "MergeTree tables with time-based partitioning and TTL policies. Materialized views pre-aggregate hourly cost summaries. Queries across months return in milliseconds.", arrow: true },
              { step: "Cost Attribution", detail: "GPU-hours multiplied by instance pricing from AWS/GCP billing APIs. Factors in spot discounts (typically 70% off). Aggregates by team, namespace, model, experiment, time range.", arrow: false },
            ].map((item, i) => (
              <div key={i}>
                <div className="flex gap-4 rounded-lg border bg-white p-5 transition-colors hover:shadow-sm" style={{ borderColor: "#e8edf2" }}>
                  <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full text-sm font-bold text-white" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>
                    {i + 1}
                  </div>
                  <div>
                    <p className="font-semibold" style={{ color: "#0E314C" }}>{item.step}</p>
                    <p className="mt-1 text-sm leading-6" style={{ color: "#6084A4" }}>{item.detail}</p>
                  </div>
                </div>
                {item.arrow && (
                  <div className="flex justify-center py-1">
                    <svg className="h-6 w-6" fill="none" viewBox="0 0 24 24" strokeWidth={2} stroke="#CDF1D8">
                      <path strokeLinecap="round" strokeLinejoin="round" d="M19.5 13.5L12 21m0 0l-7.5-7.5M12 21V3" />
                    </svg>
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════ WHO IT'S FOR ═══════════ */}
      <section className="py-20" style={{ backgroundColor: "#F7FAFD" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <SectionTitle title="Built For AI/ML Teams on Kubernetes" />

          <div className="mx-auto mt-12 grid max-w-5xl gap-8 lg:grid-cols-3">
            {[
              {
                icon: "rocket",
                color: "#CDF1D8",
                title: "AI Startups",
                desc: "Running training jobs and inference endpoints on EKS or GKE. You need cost-per-model and cost-per-experiment to make decisions about which models to pursue.",
              },
              {
                icon: "building",
                color: "#EDC3FC",
                title: "Enterprise ML Teams",
                desc: "Using LLMs across OpenAI, Anthropic, Cohere, and self-hosted models. Cross-provider cost comparison and per-team chargebacks to justify AI spending.",
              },
              {
                icon: "gear",
                color: "rgba(35,189,184,0.2)",
                title: "MLOps Teams",
                desc: "Managing mixed GPU workloads. Right-size GPU allocations, schedule jobs on spot instances where possible, and show leadership the ROI of your infrastructure.",
              },
            ].map((item) => (
              <div key={item.title} className="rounded-lg bg-white p-6 shadow-sm" style={{ border: "1px solid #e8edf2" }}>
                <div className="mb-4 inline-flex h-14 w-14 items-center justify-center rounded-full" style={{ backgroundColor: item.color }}>
                  <TargetIcon type={item.icon} />
                </div>
                <h3 className="text-lg font-semibold" style={{ color: "#0E314C" }}>{item.title}</h3>
                <p className="mt-2 text-sm leading-6" style={{ color: "#6084A4" }}>{item.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════ PRICING ═══════════ */}
      <section id="pricing" className="py-20" style={{ backgroundColor: "#F9F6F6" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <SectionTitle
            title="Simple Pricing"
            subtitle="Start free. Scale when you're ready. The agent is always open source."
          />

          <div className="mx-auto mt-12 grid max-w-5xl gap-8 lg:grid-cols-3">
            {/* Free */}
            <div className="rounded-lg bg-white p-8 shadow-sm" style={{ border: "1px solid #e8edf2" }}>
              <h3 className="text-sm font-bold uppercase tracking-wider" style={{ color: "#6084A4" }}>Free</h3>
              <p className="mt-2 text-4xl font-bold" style={{ color: "#0E314C" }}>
                <span className="text-lg align-top" style={{ color: "#44CE6F" }}>$</span>0
                <span className="text-base font-normal" style={{ color: "#6084A4" }}>/month</span>
              </p>
              <p className="mt-1 text-sm" style={{ color: "#6084A4" }}>Up to $5K monitored spend</p>
              <ul className="mt-6 space-y-3 text-sm" style={{ color: "#6084A4" }}>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Basic cost dashboards</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> 7-day data retention</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> 1 cluster</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Community support</li>
              </ul>
              <Link href="/sign-in" className="mt-8 block rounded px-4 py-2.5 text-center text-sm font-semibold uppercase tracking-wide text-white" style={{ backgroundColor: "#44CE6F" }}>
                Get Started
              </Link>
            </div>

            {/* Pro - Featured */}
            <div className="relative rounded-lg bg-white p-8 shadow-lg" style={{ border: "2px solid transparent", borderImage: "linear-gradient(135deg, #23BDB8, #43E794) 1" }}>
              <div className="absolute -top-3 left-1/2 -translate-x-1/2 rounded-full px-4 py-0.5 text-xs font-bold text-white" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>
                Most Popular
              </div>
              <h3 className="text-sm font-bold uppercase tracking-wider" style={{ color: "#6084A4" }}>Pro</h3>
              <p className="mt-2 text-4xl font-bold" style={{ color: "#0E314C" }}>
                <span className="text-lg align-top" style={{ color: "#44CE6F" }}>$</span>500
                <span className="text-base font-normal" style={{ color: "#6084A4" }}>/month</span>
              </p>
              <p className="mt-1 text-sm" style={{ color: "#6084A4" }}>Up to $50K monitored spend</p>
              <ul className="mt-6 space-y-3 text-sm" style={{ color: "#6084A4" }}>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Full cost attribution</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> 90-day data retention</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Unlimited clusters</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Optimization recommendations</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Budget alerts &amp; anomaly detection</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> CSV export</li>
              </ul>
              <Link href="/sign-in" className="mt-8 block rounded px-4 py-2.5 text-center text-sm font-semibold uppercase tracking-wide text-white" style={{ backgroundColor: "#C679E3" }}>
                Start Pro Trial
              </Link>
            </div>

            {/* Enterprise */}
            <div className="rounded-lg bg-white p-8 shadow-sm" style={{ border: "1px solid #e8edf2" }}>
              <h3 className="text-sm font-bold uppercase tracking-wider" style={{ color: "#6084A4" }}>Enterprise</h3>
              <p className="mt-2 text-4xl font-bold" style={{ color: "#0E314C" }}>Custom</p>
              <p className="mt-1 text-sm" style={{ color: "#6084A4" }}>Unlimited monitored spend</p>
              <ul className="mt-6 space-y-3 text-sm" style={{ color: "#6084A4" }}>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Everything in Pro</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> 1-year data retention</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Custom integrations</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> LLM API cost tracking</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> Dedicated support &amp; SLA</li>
                <li className="flex gap-2"><span style={{ color: "#44CE6F" }}>&#x2713;</span> SSO / SAML</li>
              </ul>
              <a href="mailto:contact@infercost.ai" className="mt-8 block rounded px-4 py-2.5 text-center text-sm font-semibold uppercase tracking-wide" style={{ backgroundColor: "#0E314C", color: "#FFFFFF" }}>
                Contact Sales
              </a>
            </div>
          </div>
        </div>
      </section>

      {/* ═══════════ TECH STACK ═══════════ */}
      <section className="py-20" style={{ backgroundColor: "#FFFFFF" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <SectionTitle
            title="Technology Stack"
            subtitle="Built with boring, proven technology that scales."
          />
          <div className="mx-auto mt-12 grid max-w-4xl grid-cols-2 gap-4 sm:grid-cols-4">
            {[
              { name: "Go", desc: "Agent & Backend", color: "#CDF1D8" },
              { name: "gRPC", desc: "Telemetry Transport", color: "#EDC3FC" },
              { name: "ClickHouse", desc: "Analytics Storage", color: "rgba(35,189,184,0.2)" },
              { name: "Next.js", desc: "Dashboard", color: "rgba(247,138,203,0.2)" },
              { name: "Helm", desc: "K8s Deployment", color: "#EDC3FC" },
              { name: "NVIDIA DCGM", desc: "GPU Metrics", color: "#CDF1D8" },
              { name: "Terraform", desc: "Infrastructure", color: "rgba(35,189,184,0.2)" },
              { name: "GitHub Actions", desc: "CI/CD", color: "rgba(247,138,203,0.2)" },
            ].map((tech) => (
              <div key={tech.name} className="rounded-lg bg-white p-4 text-center shadow-sm" style={{ border: "1px solid #e8edf2" }}>
                <div className="mx-auto mb-2 flex h-10 w-10 items-center justify-center rounded-full text-xs font-bold" style={{ backgroundColor: tech.color, color: "#0E314C" }}>
                  {tech.name.slice(0, 2)}
                </div>
                <p className="font-semibold text-sm" style={{ color: "#0E314C" }}>{tech.name}</p>
                <p className="mt-0.5 text-xs" style={{ color: "#6084A4" }}>{tech.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ═══════════ CTA BANNER ═══════════ */}
      <section className="py-20" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>
        <div className="mx-auto max-w-4xl px-6 text-center lg:px-8">
          <h2 className="text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            Stop guessing. Start measuring.
          </h2>
          <p className="mx-auto mt-4 max-w-2xl text-lg text-white/90">
            Join AI teams saving 20-40% on GPU infrastructure costs.
            Free tier available — no credit card required.
          </p>
          <div className="mt-10 flex items-center justify-center gap-4">
            <Link href="/sign-in" className="rounded px-8 py-3.5 text-sm font-semibold uppercase tracking-wide shadow-sm" style={{ backgroundColor: "#FFFFFF", color: "#0E314C" }}>
              Get Started Free
            </Link>
          </div>
        </div>
      </section>

      {/* ═══════════ FOOTER ═══════════ */}
      <footer className="py-12" style={{ backgroundColor: "#F7FAFD" }}>
        <div className="mx-auto max-w-7xl px-6 lg:px-8">
          <div className="flex flex-col items-center justify-between gap-6 sm:flex-row">
            <div className="flex items-center gap-2">
              <span className="inline-flex h-7 w-7 items-center justify-center rounded-md text-white text-xs font-bold" style={{ background: "linear-gradient(135deg, #23BDB8, #43E794)" }}>IC</span>
              <span className="text-sm font-semibold" style={{ color: "#0E314C" }}>InferCost</span>
            </div>
            <p className="text-sm" style={{ color: "#6084A4" }}>&copy; 2026 InferCost. All rights reserved.</p>
            <div className="flex gap-6">
              <a href="mailto:contact@infercost.ai" className="text-sm hover:opacity-80" style={{ color: "#6084A4" }}>Contact</a>
              <a href="#" className="text-sm hover:opacity-80" style={{ color: "#6084A4" }}>Privacy</a>
              <a href="#" className="text-sm hover:opacity-80" style={{ color: "#6084A4" }}>Terms</a>
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}

/* ── Reusable components ── */

function SectionTitle({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <div className="mx-auto max-w-3xl text-center">
      <h2 className="text-3xl font-semibold tracking-tight capitalize sm:text-4xl" style={{ color: "#0E314C" }}>
        {title}
      </h2>
      {/* Decorative bar + dot (Pasona signature) */}
      <div className="mx-auto mt-4 flex items-center justify-center gap-1">
        <div className="h-1 w-16 rounded-full" style={{ backgroundColor: "#CDF1D8" }} />
        <div className="h-2.5 w-2.5 rounded-full" style={{ backgroundColor: "#44CE6F" }} />
      </div>
      {subtitle && (
        <p className="mx-auto mt-4 max-w-xl text-base leading-7" style={{ color: "#6084A4" }} dangerouslySetInnerHTML={{ __html: subtitle }} />
      )}
    </div>
  );
}

function ArchBox({
  color,
  borderColor,
  title,
  subtitle,
  children,
}: {
  color: string;
  borderColor: string;
  title: string;
  subtitle: string;
  children?: React.ReactNode;
}) {
  return (
    <div className="rounded-lg p-3" style={{ backgroundColor: color, borderLeft: `3px solid ${borderColor}` }}>
      <p className="text-sm font-semibold" style={{ color: "#0E314C" }}>{title}</p>
      <p className="text-xs" style={{ color: "#6084A4" }}>{subtitle}</p>
      {children}
    </div>
  );
}

function TargetIcon({ type }: { type: string }) {
  const color = "#0E314C";
  if (type === "rocket") {
    return (
      <svg width="24" height="24" fill="none" viewBox="0 0 24 24" stroke={color} strokeWidth={1.5}>
        <path strokeLinecap="round" strokeLinejoin="round" d="M15.59 14.37a6 6 0 01-5.84 7.38v-4.8m5.84-2.58a14.98 14.98 0 006.16-12.12A14.98 14.98 0 009.63 8.41m5.96 5.96a14.926 14.926 0 01-5.841 2.58m-.119-8.54a6 6 0 00-7.381 5.84h4.8m2.581-5.84a14.927 14.927 0 00-2.58 5.84m2.699 2.7c-.103.021-.207.041-.311.06a15.09 15.09 0 01-2.448-2.448 14.9 14.9 0 01.06-.312m-2.24 2.39a4.493 4.493 0 00-6.233 0c.003.503.12.99.326 1.422A18.513 18.513 0 005.89 18.41c.434.206.92.323 1.422.326a4.493 4.493 0 006.233 0l-2.24-2.39z" />
      </svg>
    );
  }
  if (type === "building") {
    return (
      <svg width="24" height="24" fill="none" viewBox="0 0 24 24" stroke={color} strokeWidth={1.5}>
        <path strokeLinecap="round" strokeLinejoin="round" d="M3.75 21h16.5M4.5 3h15M5.25 3v18m13.5-18v18M9 6.75h1.5m-1.5 3h1.5m-1.5 3h1.5m3-6H15m-1.5 3H15m-1.5 3H15M9 21v-3.375c0-.621.504-1.125 1.125-1.125h3.75c.621 0 1.125.504 1.125 1.125V21" />
      </svg>
    );
  }
  return (
    <svg width="24" height="24" fill="none" viewBox="0 0 24 24" stroke={color} strokeWidth={1.5}>
      <path strokeLinecap="round" strokeLinejoin="round" d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z" />
      <path strokeLinecap="round" strokeLinejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
    </svg>
  );
}
