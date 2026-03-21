# FlexGateway: Financial Projections (36-Month Model)

*Version 1.1 — March 20, 2026*
*Prepared for: Internal planning + seed/Series A investor conversations*
*Model period: April 2026 (Month 1) — March 2029 (Month 36)*
*Approach: Bootstrap first, raise when traction justifies it*

---

## 1. ASSUMPTIONS TABLE

Every number in this model flows from these assumptions. Challenge any assumption and the downstream projections change accordingly.

### Revenue Assumptions

| Assumption | Value | Source / Justification |
|---|---|---|
| **Consulting bridge revenue (months 1-6)** | $8-12K/mo (15-20 hrs/week at $150-200/hr) | API/platform/K8s consulting; founder's existing network. Preserves 20-25 hrs/week for product development |
| **FlexGateway Cloud — Free tier** | $0/mo (up to 1M requests/mo, 1 gateway instance) | Standard OSS gateway freemium; matches Tyk Cloud free tier |
| **FlexGateway Cloud — Growth tier** | $500/mo ($6K/yr) | Below Kong Konnect (~$1,000/mo), above Tyk Cloud (~$500/mo); targets Series B-D startups |
| **FlexGateway Cloud — Business tier** | $2,000/mo ($24K/yr) | Multi-team features, advanced analytics, priority support; aligns with Gravitee Cloud pricing |
| **Enterprise Self-Hosted** | $80K/yr average (range: $50-150K) | Below Kong Enterprise ($100-500K), above Tyk Enterprise ($20-200K); mid-market positioning |
| **Free-to-Growth conversion rate** | 3% (month over month cohort conversion, after 60-day activation) | Industry benchmark: 1-3% for OSS-to-paid; using top of range because AI gateway delivers measurable cost savings |
| **Growth-to-Business upsell rate** | 1.5%/mo of Growth customers | Based on usage growth driving tier upgrades |
| **Cloud monthly churn — Growth** | 3.5% | Typical for SMB SaaS; infrastructure products slightly stickier |
| **Cloud monthly churn — Business** | 2.0% | Mid-market, higher switching costs |
| **Enterprise annual churn** | 10% | Industry standard for infrastructure; ontology data creates switching cost |
| **Enterprise sales cycle** | 3-6 months | Shorter than traditional (6-12mo) because CNCF sandbox + OSS reduces procurement friction |
| **Enterprise win rate** | 20% of qualified pipeline | Conservative for a new vendor without SOC2 initially |
| **Net revenue retention — Cloud** | 110% | Modest expansion from tier upgrades and usage growth |
| **Net revenue retention — Enterprise** | 120% | Seat expansion, additional clusters, premium block adoption |
| **Plugin marketplace launch** | Month 18 | Requires 50+ blocks in ecosystem and sufficient user base |
| **Average premium plugin price** | $200/mo per plugin per customer | Based on enterprise plugin pricing at Kong/Gravitee |
| **Marketplace commission** | 20% | Standard platform take rate (Apple 30%, Shopify 15-20%, Backstage N/A) |
| **Plugin developer adoption curve** | 5 developers at launch, +3/mo for 6 months, then +5/mo | Backstage grew from 50 to 150+ plugins in 2 years |
| **Average plugins purchased per enterprise** | 2 by month 24, 4 by month 36 | Conservative ramp |

### Cost Assumptions

| Assumption | Value | Source / Justification |
|---|---|---|
| **Senior Go Engineer (fully loaded)** | $200K/yr ($16.7K/mo) | $160-180K salary + benefits + equipment + taxes (Bay Area/remote senior) |
| **DevRel / Community Lead (fully loaded)** | $165K/yr ($13.8K/mo) | $130-145K salary + benefits + travel budget |
| **Sales / BD (fully loaded, base)** | $155K/yr ($12.9K/mo) | $120-130K base + benefits; commission separate |
| **Sales commission** | 10% of first-year ACV | Standard for infrastructure sales |
| **Solutions Engineer (fully loaded)** | $180K/yr ($15K/mo) | Technical sales support |
| **Support Engineer (fully loaded)** | $130K/yr ($10.8K/mo) | Tier 1-2 support |
| **Design (fully loaded)** | $160K/yr ($13.3K/mo) | Product/UX design |
| **Founder salary** | $0 months 1-9 (consulting covers living expenses), $10K/mo months 10+ | Below market; consulting bridge eliminates salary need early |
| **Infrastructure cost per Cloud customer** | $15/mo (Growth), $40/mo (Business) | K8s cluster share, Postgres, monitoring; improves with scale |
| **Infrastructure base cost (dev/staging/CI)** | $1.5K/mo months 1-6, $3K/mo months 7-9, $5K/mo months 10-12, $10K/mo months 13-24, $20K/mo months 25-36 | AWS/GCP startup credits offset early costs |
| **SaaS tools** | $300/mo months 1-6, $1K/mo months 7-12, $5K/mo months 13-24, $8K/mo months 25-36 | GitHub, Slack, Linear, monitoring, security tools |
| **CNCF / conference costs** | $0 months 1-4, $1.5K/mo months 5-9, $3K/mo months 10-12, $5K/mo months 13-24, $8K/mo months 25-36 | KubeCon booths ($10-20K), travel, community events |
| **Legal** | $10K one-time (month 1-2), then $1K/mo months 3-9, $2K/mo months 10+ | Incorporation, IP assignment, trademark; minimize early |
| **SOC2 audit** | $35K (month 14-15), $25K/yr renewal | Type I then Type II observation period |
| **Security audit** | $25K (month 11-12) | Third-party penetration test + code audit |
| **Marketing spend** | $0 months 1-6, $1.5K/mo months 7-9, $3K/mo months 10-12, $8K/mo months 13-24, $15K/mo months 25-36 | Content, ads, sponsorships; lean early, scale with revenue |
| **Office / coworking** | $0 months 1-6 (home office), $500/mo months 7-12, $2K/mo months 13-24, $5K/mo months 25-36 | Remote-first with occasional coworking |
| **Insurance (D&O, E&O, cyber)** | $0 months 1-12, $1K/mo months 13+ | Required for enterprise contracts |
| **CAC — Cloud (organic/content)** | $200 blended (Growth), $500 (Business) | Low because OSS funnel; DevRel + content + community |
| **CAC — Enterprise** | $15,000 per closed deal | Sales + SE time + POC costs + conference pipeline |

### Growth Assumptions

| Assumption | Value | Justification |
|---|---|---|
| **GitHub stars (month 3)** | 200 | Realistic for a well-launched Go project with AI angle |
| **GitHub stars (month 6)** | 600 | CNCF sandbox submission buzz |
| **GitHub stars (month 12)** | 3,000 | CNCF sandbox accepted, KubeCon presence |
| **GitHub stars (month 24)** | 8,000 | CNCF incubating, growing community |
| **GitHub stars (month 36)** | 15,000 | Category recognition |
| **Free Cloud signups (month 10-12)** | 30/mo growing to 50/mo | Cloud launch in month 10; slow start |
| **Free Cloud signups (month 13-24)** | 50/mo growing to 200/mo | CNCF + content + conference pipeline |
| **Free Cloud signups (month 25-36)** | 200/mo growing to 500/mo | Brand recognition + marketplace |

---

## 2. REVENUE MODEL (Monthly, 36 Months)

### Revenue Stream 0: Consulting Bridge (Months 1-9)

This is the survival mechanism. The founder does API architecture, Kubernetes platform, and AI integration consulting 15-20 hours/week while building FlexGateway the other 20-25 hours/week. This is not a distraction — it is the funding source.

| Month | Consulting Hours/Week | Rate | Monthly Consulting Revenue |
|---|---|---|---|
| 1-3 | 20 hrs | $150/hr | $12,000 |
| 4-6 | 18 hrs | $150/hr | $10,800 |
| 7-9 | 12 hrs | $175/hr | $8,400 |
| 10+ | 0 hrs (wind down) | — | $0 |

**Why this works:**
- Founder has existing consulting network (FlexIT background)
- API/K8s/AI consulting is in high demand in 2026
- Consulting engagements create potential early adopter pipeline for FlexGateway
- Revenue covers personal expenses + infrastructure costs during pure build phase
- Total consulting revenue months 1-9: ~$93K

**Why consulting stops at month 10:**
- Cloud SaaS launches and needs full attention
- If seed raised (month 9-10), consulting is no longer necessary
- If bootstrapping, Cloud revenue + reduced burn replaces consulting income

### Revenue Stream 1: FlexGateway Cloud (SaaS)

**Pricing Tiers:**

| Tier | Price | Includes | Target |
|---|---|---|---|
| **Free** | $0/mo | 1M requests/mo, 1 instance, community support, basic dashboard | Individual devs, evaluators |
| **Growth** | $500/mo | 10M requests/mo, 3 instances, team management, email support, AI cost dashboard | Startups, small teams |
| **Business** | $2,000/mo | Unlimited requests, unlimited instances, SSO, priority support, advanced analytics, ontology queries | Mid-market, multiple teams |

**Cloud revenue does not start until Month 10** (Q4 2026) when the managed SaaS launches. Months 1-9 are open-source community building funded by consulting.

### Revenue Stream 2: Enterprise Self-Hosted

**Deal Structure:**
- Annual contracts, paid upfront or quarterly
- Average deal: $80K/yr (range $50-150K)
- Includes: self-hosted data plane + cloud control plane, SSO/SCIM, GDPR workflows, SLA support
- **First enterprise deal: Month 15** (after SOC2 Type I started, security audit completed)

### Revenue Stream 3: Plugin Marketplace

**Launch: Month 18**
- 20% commission on premium plugin sales
- Average premium plugin: $200/mo per customer
- Starts small: 5 premium plugins at launch, growing to 20+ by month 36
- Revenue is a function of: (enterprise customers) x (avg plugins purchased) x (avg plugin price) x (commission rate)

### Revenue Stream 4: Support & Professional Services

| Service | Price | Available From |
|---|---|---|
| **Standard Support** (included in Growth) | Email, 24hr response | Month 10 |
| **Priority Support** (included in Business/Enterprise) | 4hr response, named contact | Month 10 |
| **Premium Support** | $3,000/mo (1hr response, dedicated SE) | Month 15 |
| **Implementation Services** | $15-25K per engagement | Month 15 |
| **Training** | $2,500/day | Month 18 |
| **Migration Services** (Kong/Apigee migration) | $10-20K per engagement | Month 18 |

### Monthly Revenue Projection Table (36 Months)

**Months 1-12: Bootstrap Phase**

| Month | Consulting Rev | Free Users | Growth Cust | Biz Cust | Ent Cust | Cloud MRR | Ent MRR | Svc MRR | Total MRR (incl consulting) | Product MRR | Cumulative Product ARR |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | $12,000 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$12,000** | $0 | $0 |
| 2 | $12,000 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$12,000** | $0 | $0 |
| 3 | $12,000 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$12,000** | $0 | $0 |
| 4 | $10,800 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$10,800** | $0 | $0 |
| 5 | $10,800 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$10,800** | $0 | $0 |
| 6 | $10,800 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$10,800** | $0 | $0 |
| 7 | $8,400 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$8,400** | $0 | $0 |
| 8 | $8,400 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$8,400** | $0 | $0 |
| 9 | $8,400 | 0 | 0 | 0 | 0 | $0 | $0 | $0 | **$8,400** | $0 | $0 |
| 10 | $0 | 30 | 1 | 0 | 0 | $500 | $0 | $0 | **$500** | $500 | $6K |
| 11 | $0 | 65 | 2 | 0 | 0 | $1,000 | $0 | $0 | **$1,000** | $1,000 | $12K |
| 12 | $0 | 105 | 4 | 0 | 0 | $2,000 | $0 | $0 | **$2,000** | $2,000 | $24K |

*Notes: Consulting revenue is the founder's income months 1-9. Product revenue (Cloud, Enterprise, Marketplace, Services) is what matters for valuation. Cloud launches month 10. Design partners are free. Total consulting income: $93,600.*

**Months 13-24: Growth Phase**

| Month | Free Users (cum) | Growth Cust | Biz Cust | Ent Cust | Cloud MRR | Ent MRR | Mktpl MRR | Svc MRR | Total Product MRR | Cumulative Product ARR |
|---|---|---|---|---|---|---|---|---|---|---|
| 13 | 155 | 6 | 0 | 0 | $3,000 | $0 | $0 | $0 | **$3,000** | $36K |
| 14 | 215 | 8 | 1 | 0 | $6,000 | $0 | $0 | $0 | **$6,000** | $72K |
| 15 | 285 | 11 | 1 | 1 | $7,500 | $6,667 | $0 | $5,000 | **$19,167** | $230K |
| 16 | 365 | 14 | 2 | 2 | $11,000 | $13,333 | $0 | $5,000 | **$29,333** | $352K |
| 17 | 455 | 18 | 3 | 3 | $15,000 | $20,000 | $0 | $8,000 | **$43,000** | $516K |
| 18 | 555 | 22 | 4 | 4 | $19,000 | $26,667 | $800 | $10,000 | **$56,467** | $678K |
| 19 | 670 | 27 | 5 | 5 | $24,500 | $33,333 | $1,200 | $12,000 | **$71,033** | $852K |
| 20 | 800 | 33 | 7 | 7 | $30,500 | $46,667 | $2,000 | $15,000 | **$94,167** | $1.13M |
| 21 | 950 | 39 | 9 | 8 | $37,500 | $53,333 | $3,200 | $15,000 | **$109,033** | $1.31M |
| 22 | 1,100 | 46 | 11 | 10 | $45,000 | $66,667 | $4,800 | $18,000 | **$134,467** | $1.61M |
| 23 | 1,280 | 53 | 14 | 12 | $54,500 | $80,000 | $6,400 | $20,000 | **$160,900** | $1.93M |
| 24 | 1,480 | 61 | 17 | 14 | $64,500 | $93,333 | $8,400 | $22,000 | **$188,233** | $2.26M |

*Notes: Enterprise deals start month 15 (post-security audit). Marketplace launches month 18. Services include implementation, training, and premium support. Growth customers reflect net of 3.5% monthly churn. Enterprise MRR = (customers x $80K/yr) / 12.*

**Months 25-36: Scale Phase**

| Month | Free Users (cum) | Growth Cust | Biz Cust | Ent Cust | Cloud MRR | Ent MRR | Mktpl MRR | Svc MRR | Total Product MRR | Cumulative Product ARR |
|---|---|---|---|---|---|---|---|---|---|---|
| 25 | 1,700 | 70 | 20 | 16 | $75,000 | $106,667 | $10,400 | $25,000 | **$217,067** | $2.60M |
| 26 | 1,950 | 80 | 24 | 18 | $88,000 | $120,000 | $12,800 | $28,000 | **$248,800** | $2.99M |
| 27 | 2,200 | 90 | 28 | 21 | $101,000 | $140,000 | $15,600 | $30,000 | **$286,600** | $3.44M |
| 28 | 2,500 | 102 | 33 | 24 | $116,000 | $160,000 | $19,200 | $33,000 | **$328,200** | $3.94M |
| 29 | 2,850 | 115 | 38 | 27 | $133,500 | $180,000 | $23,200 | $35,000 | **$371,700** | $4.46M |
| 30 | 3,200 | 128 | 43 | 30 | $151,000 | $200,000 | $27,600 | $38,000 | **$416,600** | $5.00M |
| 31 | 3,600 | 142 | 49 | 34 | $169,000 | $226,667 | $32,600 | $40,000 | **$468,267** | $5.62M |
| 32 | 4,050 | 158 | 56 | 38 | $190,000 | $253,333 | $38,000 | $43,000 | **$524,333** | $6.29M |
| 33 | 4,500 | 174 | 63 | 42 | $212,000 | $280,000 | $44,000 | $45,000 | **$581,000** | $6.97M |
| 34 | 5,000 | 192 | 71 | 47 | $238,000 | $313,333 | $50,800 | $48,000 | **$650,133** | $7.80M |
| 35 | 5,500 | 210 | 79 | 52 | $263,000 | $346,667 | $58,400 | $50,000 | **$718,067** | $8.62M |
| 36 | 6,100 | 230 | 88 | 57 | $291,000 | $380,000 | $66,800 | $53,000 | **$790,800** | $9.49M |

### Revenue Mix at Key Milestones

| Milestone | Consulting | Cloud | Enterprise | Marketplace | Services | Total MRR |
|---|---|---|---|---|---|---|
| Month 3 | 100% | 0% | 0% | 0% | 0% | $12K (consulting) |
| Month 6 | 100% | 0% | 0% | 0% | 0% | $10.8K (consulting) |
| Month 12 | 0% | 100% | 0% | 0% | 0% | $2K (product) |
| Month 18 | 0% | 34% | 47% | 1% | 18% | $56K |
| Month 24 | 0% | 34% | 50% | 4% | 12% | $188K |
| Month 30 | 0% | 36% | 48% | 7% | 9% | $417K |
| Month 36 | 0% | 37% | 48% | 8% | 7% | $791K |

*Enterprise self-hosted remains the largest product revenue stream throughout. This is consistent with Kong, Gravitee, and Tyk where enterprise licenses drive 60-70% of revenue.*

---

## 3. COST MODEL (Monthly, 36 Months)

### Team Scaling Plan

The hiring plan below reflects the **"bootstrap then raise"** path. In the bootstrap-only path (Section 5), hiring is delayed and team stays smaller.

| Month | New Hire | Role | Monthly Cost | Total Headcount |
|---|---|---|---|---|
| 1-6 | Founder only | CEO / Lead Engineer | $0 salary (consulting covers living) | 1 |
| 6 | Hire #1 | Senior Go Engineer (part-time contractor or community contributor with stipend) | $8-10K | 2 |
| 9-10 | Hire #1 converts | Senior Go Engineer (full-time, post-seed or from consulting savings) | $16.7K | 2 |
| 10 | Hire #2 | DevRel / Community Lead | $13.8K | 3 |
| 11 | Hire #3 | Engineer (Control Plane) | $16.7K | 4 |
| 12 | Hire #4 | Engineer (AI Gateway) | $16.7K | 5 |
| 14 | Hire #5 | Solutions Engineer / Tech Sales | $15.0K | 6 |
| 15 | Hire #6 | Engineer (Ontology/Graph) | $16.7K | 7 |
| 16 | Hire #7 | Account Executive | $12.9K + commission | 8 |
| 18 | Hire #8 | Engineer (Platform/Infra) | $16.7K | 9 |
| 19 | Hire #9 | Support Engineer | $10.8K | 10 |
| 21 | Hire #10 | Product Designer | $13.3K | 11 |
| 22 | Hire #11 | Engineer (Security) | $16.7K | 12 |
| 23 | Hire #12 | Account Executive #2 | $12.9K + commission | 13 |
| 24 | Hire #13-14 | 2x Engineers | $33.4K | 15 |
| 27 | Hire #15-17 | Engineer + SE + Marketing | $45.0K | 18 |
| 30 | Hire #18-21 | 2x Engineers + Support + CS | $54.2K | 22 |
| 33 | Hire #22-25 | 2x Engineers + AE + DevRel | $60.1K | 26 |
| 36 | Hire #26-28 | Engineers + Ops | $45.0K | 29 |

### Monthly Burn Table

**Months 1-12: Bootstrap Phase**

| Month | HC | Payroll | Infra | Mktg | CNCF | SaaS | Legal | Other | Total Burn | Consulting Rev | Net Burn | Cumulative Net Burn |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 1 | $0 | $1,500 | $0 | $0 | $300 | $5,000 | $0 | **$6,800** | $12,000 | -$5,200 | -$5K |
| 2 | 1 | $0 | $1,500 | $0 | $0 | $300 | $5,000 | $0 | **$6,800** | $12,000 | -$5,200 | -$10K |
| 3 | 1 | $0 | $1,500 | $0 | $0 | $300 | $1,000 | $0 | **$2,800** | $12,000 | -$9,200 | -$20K |
| 4 | 1 | $0 | $1,500 | $0 | $1,500 | $300 | $1,000 | $0 | **$4,300** | $10,800 | -$6,500 | -$26K |
| 5 | 1 | $0 | $1,500 | $0 | $1,500 | $300 | $1,000 | $0 | **$4,300** | $10,800 | -$6,500 | -$33K |
| 6 | 2 | $9,000 | $1,500 | $0 | $1,500 | $300 | $1,000 | $0 | **$13,300** | $10,800 | $2,500 | -$30K |
| 7 | 2 | $9,000 | $3,000 | $1,500 | $1,500 | $1,000 | $1,000 | $500 | **$17,500** | $8,400 | $9,100 | -$21K |
| 8 | 2 | $9,000 | $3,000 | $1,500 | $1,500 | $1,000 | $1,000 | $500 | **$17,500** | $8,400 | $9,100 | -$12K |
| 9 | 2 | $9,000 | $3,000 | $1,500 | $1,500 | $1,000 | $1,000 | $500 | **$17,500** | $8,400 | $9,100 | -$3K |
| 10 | 3 | $40,500 | $5,000 | $3,000 | $3,000 | $1,000 | $2,000 | $1,500 | **$56,000** | $500 | $55,500 | $53K |
| 11 | 4 | $57,200 | $5,000 | $3,000 | $3,000 | $1,000 | $2,000 | $14,000 | **$85,200** | $1,000 | $84,200 | $137K |
| 12 | 5 | $73,900 | $5,000 | $3,000 | $3,000 | $1,000 | $2,000 | $14,000 | **$101,900** | $2,000 | $99,900 | $237K |

*Notes: Months 1-9 the consulting revenue exceeds or nearly covers the burn rate. The founder is cash-flow neutral or positive during the build phase. Month 6 adds a part-time/contract engineer ($9K/mo). Months 10+ is where the seed round capital is deployed — founder salary starts, full-time hires accelerate. Month 11-12 "Other" includes security audit costs ($12.5K/mo).*

**Key insight: Months 1-9 cumulative net cash position is -$3K.** The founder is essentially self-funding through consulting, not burning savings. This is the bootstrap thesis: the product gets built while the founder sustains themselves.

**Months 13-24: Growth Phase (Post-Seed)**

| Month | HC | Payroll | Infra | Mktg | CNCF | SaaS | Legal | Other | Total Burn | Product Rev | Net Burn | Cumulative Net Burn |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 13 | 5 | $73,900 | $10,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$106,900** | $3,000 | $103,900 | $341K |
| 14 | 6 | $88,900 | $10,000 | $8,000 | $5,000 | $5,000 | $2,000 | $20,500 | **$139,400** | $6,000 | $133,400 | $474K |
| 15 | 7 | $105,600 | $10,000 | $8,000 | $5,000 | $5,000 | $2,000 | $20,500 | **$156,100** | $19,167 | $136,933 | $611K |
| 16 | 8 | $118,500 | $12,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$153,500** | $29,333 | $124,167 | $735K |
| 17 | 8 | $118,500 | $12,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$153,500** | $43,000 | $110,500 | $846K |
| 18 | 9 | $135,200 | $14,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$172,200** | $56,467 | $115,733 | $962K |
| 19 | 10 | $146,000 | $14,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$183,000** | $71,033 | $111,967 | $1.07M |
| 20 | 10 | $146,000 | $15,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$184,000** | $94,167 | $89,833 | $1.16M |
| 21 | 11 | $159,300 | $15,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$197,300** | $109,033 | $88,267 | $1.25M |
| 22 | 12 | $176,000 | $16,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$215,000** | $134,467 | $80,533 | $1.33M |
| 23 | 13 | $188,900 | $16,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$227,900** | $160,900 | $67,000 | $1.40M |
| 24 | 15 | $222,300 | $18,000 | $8,000 | $5,000 | $5,000 | $2,000 | $3,000 | **$263,300** | $188,233 | $75,067 | $1.47M |

*Notes: Month 14-15 "Other" includes SOC2 Type I audit cost ($17.5K/mo). Seed round ($2-2.5M raised month 9-10) funds this phase. Net burn declining as product revenue scales.*

**Months 25-36: Scale Phase (Post-Series A)**

| Month | HC | Payroll | Infra | Mktg | CNCF | SaaS | Legal | Other | Total Burn | Product Rev | Net Burn | Cumulative Net Burn |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 25 | 15 | $222,300 | $20,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$280,300** | $217,067 | $63,233 | $1.54M |
| 26 | 15 | $222,300 | $20,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$280,300** | $248,800 | $31,500 | $1.57M |
| 27 | 18 | $267,300 | $22,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$327,300** | $286,600 | $40,700 | $1.61M |
| 28 | 18 | $267,300 | $24,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$329,300** | $328,200 | $1,100 | $1.61M |
| 29 | 18 | $267,300 | $26,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$331,300** | $371,700 | -$40,400 | $1.57M |
| 30 | 22 | $321,500 | $28,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$387,500** | $416,600 | -$29,100 | $1.54M |
| 31 | 22 | $321,500 | $30,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$389,500** | $468,267 | -$78,767 | $1.46M |
| 32 | 22 | $321,500 | $32,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$391,500** | $524,333 | -$132,833 | $1.33M |
| 33 | 26 | $381,600 | $34,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$453,600** | $581,000 | -$127,400 | $1.20M |
| 34 | 26 | $381,600 | $36,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$455,600** | $650,133 | -$194,533 | $1.01M |
| 35 | 26 | $381,600 | $38,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$457,600** | $718,067 | -$260,467 | $0.75M |
| 36 | 29 | $426,600 | $40,000 | $15,000 | $8,000 | $8,000 | $2,000 | $5,000 | **$504,600** | $790,800 | -$286,200 | $0.46M |

*Cash flow turns positive month 29. By month 36, generating $286K/mo positive cash flow. Cumulative net burn peaks at ~$1.61M around month 27-28, meaning total external funding needed is roughly $1.61M beyond consulting revenue. This is achievable with a $2-2.5M seed round alone.*

### Cost Summary by Category (Annualized)

| Category | Year 1 | Year 2 | Year 3 |
|---|---|---|---|
| **Payroll** | $282K | $1.68M | $3.78M |
| **Infrastructure** | $32K | $162K | $350K |
| **Marketing** | $14K | $96K | $180K |
| **CNCF / Conferences** | $18K | $60K | $96K |
| **SaaS Tools** | $7K | $60K | $96K |
| **Legal** | $21K | $24K | $24K |
| **Other (audits, insurance, office)** | $34K | $65K | $60K |
| **Total** | **$408K** | **$2.15M** | **$4.59M** |

*Year 1 burn is dramatically lower than a funded-from-day-1 model because months 1-9 are lean bootstrap operations.*

---

## 4. THREE SCENARIOS

### Bear Case (20% goes right)

**What goes wrong:**
- CNCF sandbox application delayed or rejected on first attempt
- AI gateway market consolidates faster than expected; Kong/Cloudflare ship competitive AI features by late 2026
- Free-to-paid conversion is 1% instead of 3%
- Enterprise sales cycle is 9+ months; only 3-4 deals close in first 24 months
- Seed round takes until month 14-15 and raises only $1.5M
- Plugin marketplace never reaches critical mass
- Consulting revenue drops to $5K/mo as engagements end

**Bear Case Revenue Trajectory:**

| Milestone | Timeline | Value |
|---|---|---|
| First product dollar | Month 12 | $500/mo |
| $10K MRR | Month 22 | $10K/mo |
| $50K MRR | Month 32 | $50K/mo |
| $100K MRR | Month 36+ | Not reached in 36 months |
| Month 36 MRR | Month 36 | $65K |
| Month 36 ARR | Month 36 | $780K |

**Bear Case Funding:**
- Consulting revenue (months 1-9): $70K (lower utilization)
- Angels/small pre-seed (month 6-8): $100-200K
- Seed: $1.5M at $6M post-money (month 14-15, delayed)
- Series A: Not raised in 36-month window; need bridge of $1-2M at month 28
- **Total external funding needed: $2.7-3.2M over 36 months**
- Team peaks at 12 people

**Bear Case Key Risk:** If seed is delayed past month 15, the product timeline slips proportionally. Must demonstrate enough traction for a bridge or pivot to heavier consulting/services revenue to survive.

### Base Case (50% goes right) — "Bootstrap Then Raise"

**What goes right:**
- Consulting sustains founder through month 9 with minimal savings burn
- CNCF sandbox accepted month 8-9
- AI gateway positioning generates strong top-of-funnel
- Seed round ($2-2.5M) closes month 9-10, triggered by: working product + CNCF sandbox + 500+ stars + 5-10 users
- 3% free-to-paid conversion holds
- Enterprise deals start month 15; close 2-3 per quarter by month 24
- Series A ($8-12M) closes month 20-22
- Plugin marketplace generates modest but growing revenue from month 18

**Base Case Revenue Trajectory:**

| Milestone | Timeline | Value |
|---|---|---|
| First consulting dollar | Month 1 | $12K/mo (consulting) |
| First product dollar | Month 10 | $500/mo |
| $10K MRR (product) | Month 15 | $19K/mo |
| $50K MRR | Month 18 | $56K/mo |
| $100K MRR | Month 20 | $94K/mo |
| $200K MRR | Month 24 | $188K/mo |
| $500K MRR | Month 31 | $468K/mo |
| Month 36 MRR | Month 36 | $791K/mo |
| Month 36 ARR | Month 36 | $9.5M |

**Base Case Funding:**
- Consulting revenue (months 1-9): $93.6K (self-sustaining during build)
- Seed: $2-2.5M at $10M post-money (month 9-10)
- Series A: $8-12M at $40-50M post-money (month 20-22)
- **Total external funding raised: $10-14.5M over 36 months**
- Team reaches 29 people by month 36
- **Cash flow positive: Month 29** (monthly product revenue exceeds monthly burn)

### Bull Case (80% goes right)

**What goes right:**
- Consulting clients become first FlexGateway adopters (warm pipeline)
- CNCF sandbox accepted month 7 (accelerated due to strong launch)
- Viral HN/Reddit launch drives 500+ stars in first month
- AI governance need becomes urgent due to a high-profile AI incident
- Conversion rates hit 5% due to measurable AI cost savings
- Enterprise pull (inbound) starts month 12 instead of month 15
- Seed round ($3M) closes month 7-8 with competitive term sheet (consulting traction + product + community = strong signal)
- Series A ($15M) closes month 16-18
- Plugin ecosystem takes off with AI model providers building integrations proactively

**Bull Case Revenue Trajectory:**

| Milestone | Timeline | Value |
|---|---|---|
| First product dollar | Month 8 | $1K/mo (early Cloud beta) |
| $10K MRR | Month 12 | $12K/mo |
| $50K MRR | Month 15 | $55K/mo |
| $100K MRR | Month 17 | $105K/mo |
| $500K MRR | Month 26 | $520K/mo |
| $1M MRR | Month 31 | $1.05M/mo |
| Month 36 MRR | Month 36 | $1.8M/mo |
| Month 36 ARR | Month 36 | $21.6M |

**Bull Case Funding:**
- Consulting revenue (months 1-7): $78K
- Seed: $3M at $12M post-money (month 7-8)
- Series A: $15M at $75M post-money (month 16-18)
- Series B: $35M at $200M+ post-money (month 30-32)
- **Total external funding raised: $53M over 36 months**
- Team reaches 40+ people by month 36
- **Cash flow positive: Month 26-28**

### Scenario Comparison Summary

| Metric | Bear | Base | Bull |
|---|---|---|---|
| Consulting total (months 1-9) | $70K | $94K | $78K |
| Month 12 Product MRR | $500 | $2,000 | $12,000 |
| Month 24 Product MRR | $25K | $188K | $420K |
| Month 36 Product MRR | $65K | $791K | $1.8M |
| Month 36 Product ARR | $780K | $9.5M | $21.6M |
| Total external funding raised | $2.7-3.2M | $10-14.5M | $53M |
| Team size (month 36) | 12 | 29 | 40+ |
| CNCF status (month 36) | Sandbox | Incubating | Graduated application |
| Enterprise customers (month 36) | 8 | 57 | 120+ |
| Probability weight | 30% | 50% | 20% |
| **Weighted ARR (month 36)** | | **$8.93M** | |

---

## 5. FUNDING PLAN: TWO PATHS

### Path A: Bootstrap Then Raise (Recommended)

This is the primary plan. Bootstrap through the build phase, raise when traction makes it compelling.

#### Phase 1: Self-Funded Bootstrap (Months 1-9)

**Capital required: $0 external. Consulting revenue covers costs.**

| Month | Consulting In | Burn | Net Cash Flow | Cumulative Position |
|---|---|---|---|---|
| 1 | $12,000 | $6,800 | +$5,200 | +$5K |
| 2 | $12,000 | $6,800 | +$5,200 | +$10K |
| 3 | $12,000 | $2,800 | +$9,200 | +$20K |
| 4 | $10,800 | $4,300 | +$6,500 | +$26K |
| 5 | $10,800 | $4,300 | +$6,500 | +$33K |
| 6 | $10,800 | $13,300 | -$2,500 | +$30K |
| 7 | $8,400 | $17,500 | -$9,100 | +$21K |
| 8 | $8,400 | $17,500 | -$9,100 | +$12K |
| 9 | $8,400 | $17,500 | -$9,100 | +$3K |

**The founder finishes month 9 roughly break-even** on cash — no savings burned, no external funding consumed. The product exists, the community is growing, and the founder has preserved 100% equity.

What this phase delivers:
- Working gateway with published benchmarks (month 3)
- 200+ GitHub stars (month 3)
- Part-time engineer onboarded (month 6)
- CNCF sandbox application submitted (month 5-6)
- 500+ GitHub stars (month 8-9)
- 5-10 companies evaluating in dev/staging
- Consulting clients as potential early adopters

**Safety margin:** If consulting dips, the founder has $30K of accumulated surplus from months 1-5. Total buffer before needing external money: ~3 months.

#### Phase 2: Pre-Seed / Angel (Months 6-9, if needed)

**Raise: $100-300K only if:**
- Consulting revenue drops below $6K/mo
- Want to bring engineer to full-time sooner
- Conference travel or legal costs exceed consulting surplus

**Sources:**
- Angels from API/infrastructure community
- SAFE notes with $5-8M cap
- AWS/GCP startup credits ($25-100K value, not cash)

**This phase is optional.** If consulting sustains the burn, skip it and preserve equity.

#### Phase 3: Seed Round (Months 9-10)

**Trigger: Raise becomes compelling, not desperate.**

The seed is triggered when these conditions are met:
- Working product handling real traffic
- CNCF sandbox accepted (or application strong)
- 500+ GitHub stars
- 5-10 companies actively using
- $5-10K MRR (from first Cloud customers in month 10-11)
- Clear pipeline of enterprise design partners

**Terms:**
- Raise: $2-2.5M
- Valuation: $10M post-money (20-25% dilution)
- Instrument: Priced seed round or SAFE with $10M cap
- Target investors: Amplify Partners, Heavybit, Boldstart Ventures, Unusual Ventures
- Infrastructure-focused funds that understand the CNCF/OSS playbook

**Why investors fund this:**
- Founder bootstrapped through the build phase — signal of discipline and resourcefulness
- Product exists and has users — not a pitch deck
- CNCF sandbox accepted — credibility
- Consulting-to-product transition is clean — founder going full-time on product
- AI gateway market timing is now

**Use of Funds (18-month runway to Series A):**

| Category | Amount | % |
|---|---|---|
| Team (4-5 hires months 10-15) | $1.2M | 52% |
| Infrastructure scaling | $150K | 7% |
| Marketing / conferences / DevRel | $200K | 9% |
| SOC2 + security audit | $60K | 3% |
| Legal / insurance | $40K | 2% |
| Operating reserve (6 months buffer) | $600K | 27% |

#### Phase 4: Series A (Months 20-22)

**Terms:**
- Raise: $8-12M
- Valuation: $40-50M post-money (20-25% dilution)
- Target investors: Redpoint, Greylock, Index Ventures, GV — firms with API/infrastructure portfolio

**What unlocks this round:**
- $150K+ MRR ($1.8M+ ARR run rate)
- CNCF incubating (accepted or imminent)
- 10+ paying enterprise customers
- 120%+ net revenue retention
- 5,000+ GitHub stars
- SOC2 Type II in progress

**Use of Funds (24-month runway to profitability):**

| Category | Amount | % |
|---|---|---|
| Team scaling (10 to 25+ people) | $5.5M | 55% |
| Enterprise GTM (sales, SE, marketing) | $1.5M | 15% |
| Infrastructure | $700K | 7% |
| R&D (Graph RAG, agent mesh, marketplace) | $500K | 5% |
| International expansion | $300K | 3% |
| Operating reserve | $1.5M | 15% |

### Path B: Bootstrap Only (No External Funding)

**For comparison: what happens if you never raise.**

#### Bootstrap-Only Constraints
- Team stays at 1-2 people through month 12, grows to 3-4 by month 18 only from product revenue
- No paid marketing; growth is 100% organic/content/community
- Enterprise features delayed 6-12 months (no SOC2 until revenue funds it)
- CNCF timeline slips (fewer maintainers, less community investment)

#### Bootstrap-Only Revenue Path

| Month | Headcount | Consulting Rev | Product MRR | Total Monthly Income | Monthly Burn | Net |
|---|---|---|---|---|---|---|
| 1-3 | 1 | $12,000 | $0 | $12,000 | $3,000 | +$9K |
| 4-6 | 1 | $10,800 | $0 | $10,800 | $4,000 | +$7K |
| 7-9 | 1 | $8,400 | $0 | $8,400 | $5,000 | +$3K |
| 10-12 | 1 | $4,000 | $1,000 | $5,000 | $5,000 | $0 |
| 13-15 | 2 | $0 | $5,000 | $5,000 | $22,000 | -$17K |
| 16-18 | 2 | $0 | $12,000 | $12,000 | $22,000 | -$10K |
| 19-21 | 3 | $0 | $25,000 | $25,000 | $35,000 | -$10K |
| 22-24 | 4 | $0 | $45,000 | $45,000 | $50,000 | -$5K |
| 25-30 | 5 | $0 | $80,000 | $80,000 | $65,000 | +$15K |
| 31-36 | 6-8 | $0 | $140,000 | $140,000 | $90,000 | +$50K |

**Bootstrap-Only Milestones:**
- $10K MRR: Month 17 (vs month 15 with seed)
- $50K MRR: Month 24 (vs month 18 with seed)
- $100K MRR: Month 30 (vs month 20 with seed)
- Cash flow positive: Month 25 (but with tiny team)
- Month 36 MRR: ~$140K
- Month 36 ARR: ~$1.7M
- Team: 6-8 people

**Bootstrap savings accumulated months 1-12:** ~$60K from consulting surplus. This funds the gap in months 13-24 when product revenue has not caught up to expenses. Total external capital needed: $0. Total savings drawdown: ~$80K peak around month 24.

### The Inflection Point: When Raising Becomes Compelling

The decision to raise is not binary. Here is what the data shows at each milestone:

| Milestone | Product MRR | Stars | Users | Raise? | Why / Why Not |
|---|---|---|---|---|---|
| Month 3 (MVP launch) | $0 | 200 | 10 | **No** | Nothing to value yet. Founder has no leverage. |
| Month 6 (CNCF app) | $0 | 600 | 30 | **Maybe** | If a strong angel wants in at a reasonable cap ($5-8M), take $100-200K. Otherwise, keep going. |
| Month 9 (CNCF sandbox) | $0 | 800 | 50 | **Yes, if sandbox accepted** | CNCF sandbox + working product + community = fundable seed story. This is the optimal moment: maximum leverage, minimum dilution. |
| Month 12 (first revenue) | $2K | 3,000 | 100 | **Yes** | If not raised at month 9, definitely raise now. Revenue + community + CNCF = strong position. |
| Month 15 (enterprise traction) | $19K | 4,000 | 200 | **Mandatory** | Enterprise deals require team. Cannot serve enterprise customers with 1-2 people. |

**The optimal raise window is months 9-12.** Before month 9, there is not enough traction to justify a good valuation. After month 15, the lack of a team becomes a bottleneck that constrains revenue growth.

**The "stay bootstrapped" decision makes sense only if:**
1. The founder is willing to accept $1-2M ARR as the ceiling for 3+ years
2. The AI timing window is less important than equity preservation
3. Enterprise customers are not the primary target (pure developer tool positioning)
4. The founder can sustain 2-3 years of 1-2 person operation without burnout

---

## 6. KEY METRICS OVER TIME

### Monthly Metrics Dashboard (Base Case: Bootstrap Then Raise)

**Months 1-12:**

| Metric | M3 | M6 | M9 | M12 |
|---|---|---|---|---|
| **Total monthly income** | $12K (consulting) | $10.8K (consulting) | $8.4K (consulting) | $2K (product) |
| **Product MRR** | $0 | $0 | $0 | $2,000 |
| **Product ARR** | $0 | $0 | $0 | $24K |
| **Customers (paid)** | 0 | 0 | 0 | 4 |
| **Free Cloud users** | 0 | 0 | 0 | 105 |
| **Enterprise customers** | 0 | 0 | 0 | 0 |
| **Conversion rate** | N/A | N/A | N/A | 3.0% |
| **Monthly churn (Cloud)** | N/A | N/A | N/A | 3.5% |
| **CAC (Cloud)** | N/A | N/A | N/A | $200 |
| **LTV (Growth, est.)** | N/A | N/A | N/A | $14,286 |
| **LTV:CAC** | N/A | N/A | N/A | 71:1 |
| **Monthly burn** | $2.8K | $13.3K | $17.5K | $102K |
| **Net burn (after all revenue)** | -$9.2K (positive!) | $2.5K | $9.1K | $100K |
| **Cash in bank** | ~$20K surplus | ~$30K surplus | ~$3K surplus | ~$2.1M (post-seed) |
| **Runway (months)** | Indefinite (consulting > burn) | 5 mo (tightening) | 0.3 mo (raise now) | 21 mo |
| **Headcount** | 1 | 2 | 2 | 5 |

*LTV calculation: Growth tier $500/mo / 3.5% churn = $14,286. LTV:CAC is high early because CAC is nearly zero (organic/OSS funnel). This normalizes as paid marketing begins.*

**Months 13-24:**

| Metric | M15 | M18 | M21 | M24 |
|---|---|---|---|---|
| **Product MRR** | $19,167 | $56,467 | $109,033 | $188,233 |
| **Product ARR** | $230K | $678K | $1.31M | $2.26M |
| **Cloud customers (paid)** | 12 | 26 | 48 | 78 |
| **Enterprise customers** | 1 | 4 | 8 | 14 |
| **Free users (cum)** | 285 | 555 | 950 | 1,480 |
| **Conversion rate** | 3.0% | 3.0% | 3.0% | 3.0% |
| **Monthly churn (Cloud Growth)** | 3.5% | 3.5% | 3.5% | 3.5% |
| **Monthly churn (Cloud Business)** | 2.0% | 2.0% | 2.0% | 2.0% |
| **Annual churn (Enterprise)** | 10% | 10% | 10% | 10% |
| **CAC (Cloud, blended)** | $250 | $300 | $350 | $400 |
| **CAC (Enterprise)** | $15,000 | $15,000 | $15,000 | $15,000 |
| **LTV (Growth)** | $14,286 | $14,286 | $14,286 | $14,286 |
| **LTV (Business)** | $100,000 | $100,000 | $100,000 | $100,000 |
| **LTV (Enterprise)** | $800,000 | $800,000 | $800,000 | $800,000 |
| **LTV:CAC (Cloud, blended)** | 45:1 | 35:1 | 30:1 | 25:1 |
| **LTV:CAC (Enterprise)** | 53:1 | 53:1 | 53:1 | 53:1 |
| **Monthly burn** | $156K | $172K | $197K | $263K |
| **Net burn** | $137K | $116K | $88K | $75K |
| **Burn multiple** | 7.1x | 2.1x | 0.8x | 0.4x |
| **Cash in bank** | ~$1.6M | ~$1.0M | ~$10.3M | ~$10.0M |
| **Runway (months)** | 12 | 9 | 117 | 133 |
| **Headcount** | 7 | 9 | 11 | 15 |

*Burn multiple = net burn / net new ARR. Below 1.0x is excellent. Series A raised month 20-22 extends runway to 10+ years; effectively the company never needs another round unless it chooses to accelerate.*

**Months 25-36:**

| Metric | M27 | M30 | M33 | M36 |
|---|---|---|---|---|
| **Product MRR** | $287K | $417K | $581K | $791K |
| **Product ARR** | $3.44M | $5.00M | $6.97M | $9.49M |
| **Cloud customers (paid)** | 118 | 171 | 237 | 318 |
| **Enterprise customers** | 21 | 30 | 42 | 57 |
| **Free users (cum)** | 2,200 | 3,200 | 4,500 | 6,100 |
| **NRR (Cloud)** | 110% | 110% | 110% | 110% |
| **NRR (Enterprise)** | 120% | 120% | 120% | 120% |
| **CAC (Cloud, blended)** | $500 | $600 | $700 | $800 |
| **CAC (Enterprise)** | $18,000 | $20,000 | $22,000 | $25,000 |
| **LTV:CAC (Cloud)** | 18:1 | 15:1 | 13:1 | 11:1 |
| **LTV:CAC (Enterprise)** | 44:1 | 40:1 | 36:1 | 32:1 |
| **Monthly burn** | $327K | $388K | $454K | $505K |
| **Net burn** | $41K | -$29K | -$127K | -$286K |
| **Burn multiple** | 0.1x | -0.1x | -0.3x | -0.4x |
| **Headcount** | 18 | 22 | 26 | 29 |

*Negative net burn = cash flow positive. The base case reaches cash flow breakeven month 29 and generates $286K/mo positive cash flow by month 36. The company is self-sustaining without further fundraising.*

### Cumulative Cash Position (Base Case: Bootstrap Then Raise)

| Month | Event | Cash In | Cash Out | Balance |
|---|---|---|---|---|
| 0 | Start | $0 | $0 | $0 |
| 1-5 | Consulting surplus accumulates | $58K consulting | $25K burn | +$33K |
| 6-9 | Consulting covers most costs | $38K consulting | $66K burn | +$5K |
| 10 | **Seed round closes** | $2.25M (seed) + $500 (product) | $56K burn | $2.2M |
| 12 | Year 1 end | $3K product | $187K burn | $2.0M |
| 15 | Enterprise revenue starts | $28K product | $399K burn | $1.6M |
| 18 | Marketplace launches | $129K product | $478K burn | $1.1M |
| 20 | Series A (month 20-22) | $10M (Series A) + $188K | $368K burn | $10.4M |
| 24 | Year 2 end | $683K product | $906K burn | $10.1M |
| 30 | Cash flow positive | $1.97M product | $2.05M burn | $10.0M |
| 36 | Year 3 end | $3.78M product | $2.61M burn | $11.2M |

*By month 36, the company holds $11.2M in cash with positive monthly cash flow. The Series A capital is largely preserved as a growth war chest. The company could forgo Series B entirely and grow from cash flow.*

---

## 7. INVESTOR-READY SUMMARY

### The Ask

**Seed Round: $2-2.5M at $10M post-money valuation**

*Raising in Q4 2026 / Q1 2027 (months 9-12)*

### Why This Founder Deserves the Check

This is not a pitch-deck founder asking for money to build a prototype. This founder:
1. **Bootstrapped the build phase.** Consulting revenue funded 9 months of development with zero external capital.
2. **Shipped a working product.** Gateway handling real traffic, published benchmarks, functioning plugin SDK.
3. **Built community traction.** 500+ GitHub stars, 50+ companies evaluating, CNCF sandbox accepted.
4. **Has paying customers.** First Cloud customers converting in month 10-11.
5. **Made the hard tradeoff.** 20+ hours/week coding the product while consulting to survive. That is the signal VCs look for.

### What the $2-2.5M Funds

| Priority | Amount | What It Delivers |
|---|---|---|
| **Engineering team** (3-4 hires) | $1.2M | Ontology graph, enterprise features, AI gateway hardening |
| **Go-to-market** (DevRel + conferences) | $200K | KubeCon presence, community growth to 3,000+ stars |
| **Infrastructure** | $150K | Production-grade SaaS, multi-region |
| **Compliance** | $60K | SOC2 Type I, third-party security audit |
| **Legal / insurance** | $40K | Enterprise contract readiness |
| **Operating reserve** | $600K | 6 months buffer |

### What the Investor Gets

**Ownership:** 20-25% at seed.

**Expected return scenario (base case):**
- Series A at $40-50M post-money (month 20-22) = 4-5x paper return in 10-12 months
- If Series B at $200M+ (month 30-32, bull case) = 20x paper return in 20-22 months

**Downside protection:**
- Apache 2.0 open-source project with CNCF governance = asset value independent of company
- Enterprise self-hosted revenue model = predictable, contracted ARR
- Founder has demonstrated ability to operate lean (bootstrapped 9 months on consulting)
- Composition architecture (not built from scratch) = lower technical risk
- Multiple acquirer universe

### The Milestones (What Proves This Works)

| Milestone | Timeline | Why It Matters |
|---|---|---|
| **$10K+ MRR** | Month 14-15 | Product-market fit; real companies paying |
| **CNCF sandbox accepted** | Month 8-9 (pre-raise) | Credibility unlock; enterprise procurement shortcut |
| **5 enterprise design partners** | Month 12-15 | Validates enterprise willingness to adopt |
| **3,000+ GitHub stars** | Month 12 | Community traction; developer mindshare |
| **$100K MRR** | Month 20 | Series A unlock; scalable revenue engine |
| **CNCF incubating** | Month 22-24 | "Safe to evaluate" signal for Fortune 500 |
| **SOC2 Type II** | Month 24-26 | Enterprise checkbox eliminated |
| **$500K MRR** | Month 31 | Category leadership trajectory |

### Comparable Exits

| Company | Acquirer | Price | Year | What They Were |
|---|---|---|---|---|
| **Apigee** | Google | $625M | 2016 | API management platform |
| **MuleSoft** | Salesforce | $6.5B | 2018 | Integration + API management |
| **NGINX** | F5 Networks | $670M | 2019 | Open-source proxy/gateway |
| **Kong** | Private (last round) | $1.4B valuation | 2021 | Open-core API gateway |
| **Solo.io** | Private (last round) | ~$500M+ valuation | 2022 | Envoy-based API gateway |
| **Neosec** | Akamai | ~$100M+ | 2023 | API security |
| **Codefresh** | Octopus Deploy | Undisclosed | 2024 | Argo-based CI/CD (CNCF project) |

**Relevant patterns:**
- API management companies are acquired for 10-20x ARR
- CNCF projects command premium valuations (credibility + community + switching costs)
- AI-native positioning adds a multiplier in 2026+ market
- At $10M ARR (month 36 base case), comparable exit range: **$100-200M**
- At $20M ARR (month 36 bull case), comparable exit range: **$200-400M**

**Strategic acquirers:**
- **Datadog** — API observability expansion
- **Cloudflare** — CNCF community + enterprise base
- **Palo Alto Networks** — API security + governance
- **ServiceNow** — knowledge graph / ontology alignment
- **Cisco/Splunk** — API governance for enterprise networking
- **Elastic** — API observability + intelligence layer

### Why This Investment, Why Now

1. **The founder bootstrapped the hardest part.** The product exists. The risk is execution, not inception. Seed money accelerates a working business, not a hypothesis.

2. **The AI gateway market is forming right now.** Every 6-month delay costs market position. Kong's AI gateway is bolted onto 2015 architecture. FlexGateway is purpose-built.

3. **The ontology is a genuine 0-to-1 innovation.** No competing API platform has a knowledge graph. Adding one to Kong requires multi-year replatforming.

4. **CNCF governance is a procurement shortcut.** After HashiCorp BSL and Redis license changes, enterprises require foundation-governed projects. CNCF sandbox acceptance converts a bootstrapped project into enterprise-evaluable overnight.

5. **Capital efficiency is proven.** $0 external funding through 9 months of build. The founder knows how to stretch dollars. The seed funds growth, not survival.

---

## APPENDIX A: Sensitivity Analysis

### What Breaks the Model

| Variable | Base Assumption | Break Point | Impact |
|---|---|---|---|
| Consulting revenue (months 1-9) | $8-12K/mo | Below $5K/mo | Need $30-50K personal savings or angel bridge to survive build phase |
| Free-to-paid conversion | 3% | Below 1% | Month 36 ARR drops to $3.2M; may need additional round |
| Enterprise deal size | $80K/yr | Below $40K/yr | Enterprise stream halved; total ARR ~$6.5M at month 36 |
| Monthly cloud churn | 3.5% | Above 6% | Cloud revenue stalls; customers churn faster than acquired |
| Enterprise annual churn | 10% | Above 25% | Enterprise ARR flattens after month 24 |
| Seed round timing | Month 9-10 | Delayed past month 14 | Forced to stay at 2 people; all timelines slip 6-9 months |
| Hiring timeline | Per plan | 3-month delay per hire | Revenue milestones slip proportionally |
| CNCF sandbox | Month 8-9 | Rejected | Seed valuation drops 30-40%; pivot to pure AI gateway positioning |

### Revenue Per Employee (Efficiency Check)

| Month | Headcount | Product ARR | ARR/Employee |
|---|---|---|---|
| 9 | 2 | $0 | $0 (pre-revenue, expected) |
| 12 | 5 | $24K | $5K (early stage, expected) |
| 18 | 9 | $678K | $75K |
| 24 | 15 | $2.26M | $151K |
| 30 | 22 | $5.00M | $227K |
| 36 | 29 | $9.49M | $327K |

*Industry benchmark for SaaS at scale: $200-300K ARR/employee. FlexGateway crosses $200K at month 28, indicating efficient team scaling relative to revenue.*

### APPENDIX B: Bootstrap Cash Flow Detail (Months 1-9)

This is the critical section for the "can the founder survive?" question.

**Monthly Cash Flow During Bootstrap:**

| Month | Consulting In | Product Rev | Total In | Payroll | Infra | SaaS | Legal | CNCF | Mktg | Other | Total Out | Net | Cumulative |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | $12,000 | $0 | $12,000 | $0 | $1,500 | $300 | $5,000 | $0 | $0 | $0 | $6,800 | +$5,200 | +$5,200 |
| 2 | $12,000 | $0 | $12,000 | $0 | $1,500 | $300 | $5,000 | $0 | $0 | $0 | $6,800 | +$5,200 | +$10,400 |
| 3 | $12,000 | $0 | $12,000 | $0 | $1,500 | $300 | $1,000 | $0 | $0 | $0 | $2,800 | +$9,200 | +$19,600 |
| 4 | $10,800 | $0 | $10,800 | $0 | $1,500 | $300 | $1,000 | $1,500 | $0 | $0 | $4,300 | +$6,500 | +$26,100 |
| 5 | $10,800 | $0 | $10,800 | $0 | $1,500 | $300 | $1,000 | $1,500 | $0 | $0 | $4,300 | +$6,500 | +$32,600 |
| 6 | $10,800 | $0 | $10,800 | $9,000 | $1,500 | $300 | $1,000 | $1,500 | $0 | $0 | $13,300 | -$2,500 | +$30,100 |
| 7 | $8,400 | $0 | $8,400 | $9,000 | $3,000 | $1,000 | $1,000 | $1,500 | $1,500 | $500 | $17,500 | -$9,100 | +$21,000 |
| 8 | $8,400 | $0 | $8,400 | $9,000 | $3,000 | $1,000 | $1,000 | $1,500 | $1,500 | $500 | $17,500 | -$9,100 | +$11,900 |
| 9 | $8,400 | $0 | $8,400 | $9,000 | $3,000 | $1,000 | $1,000 | $1,500 | $1,500 | $500 | $17,500 | -$9,100 | +$2,800 |

**Total consulting revenue (9 months): $93,600**
**Total burn (9 months): $90,800**
**Net position at month 9: +$2,800**

The founder needs approximately $0 in savings to execute the bootstrap phase, assuming consulting revenue holds at projected levels. The $30K surplus accumulated in months 1-5 funds the deficit in months 6-9 when the first contractor/hire is onboarded.

**Stress test: What if consulting is 30% lower?**
- Total consulting revenue: $65.5K
- Total burn: $90.8K
- Deficit: -$25.3K
- Required: $25-30K in personal savings or a small angel check ($50K SAFE)
- Still survivable. The bootstrap thesis holds even with significant consulting underperformance.

---

*This model is built on conservative-to-moderate assumptions. The bootstrap-first approach means the first 9 months cost almost nothing in external capital. The consulting bridge is not a distraction — it is the funding source that preserves equity and proves founder discipline. Every projection beyond month 9 is defensible: pricing benchmarks against existing competitors, conversion rates within industry norms, team costs at market rates, and growth curves that require no viral miracles.*

*The bear case shows survival. The base case shows a fundable, eventually profitable company. The bull case shows a category winner.*

*The truth will be somewhere in between, and the consulting bridge means you survive long enough to find out.*

*Last updated: March 20, 2026*
