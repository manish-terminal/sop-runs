---
title: "SOP Runs — Implementation Plan"
category: saas
tags: [saas, impl-plan, spray-track, productivity]
status: draft
created: 2026-04-14
updated: 2026-04-17
enhancement_note: "2026-04-16 — Lambda naming standardised to `SOPRunsBackendLambda-Prod` (single function, all routes). Added Competitive Moat & Differentiation section. 2026-04-15 — Cognito removed; replaced with magic-link auth (SES+DDB). Added Tools/Infra table."
slug: "sop_runs"
queue_rank: 15
score: "18/25"
related: ["[[ACTION_PLAN_SAAS]]", "[[saas/saas_ideas]]", "[[analysis/saas_queue_50_council_5agent_2026-04-14]]", "[[analysis/sop_runs_recheck_council_3agent_2026-04-15]]"]
---
# SOP Runs — Implementation Plan

**Rank #15 · 18/25 (was 21/25) · Buyer: SMB ops (restaurants/clinics/gyms) · Domain: `sopruns.asoasis.tech`**

> [!warning] Build-gate FAIL (18/25 < 20). 15 Apr 2026 3-agent recheck demoted on Dem/Dist cannibalization. See [[analysis/sop_runs_recheck_council_3agent_2026-04-15]]. Do NOT `cdk deploy` until narrowed to ONE vertical (restaurants OR clinics OR gyms) and re-scored ≥20.

> [!info] **Mandate 5a hosting stack (ACTION_PLAN_SAAS §5a):** Netlify landing · AWS Lambda Go **`SOPRunsBackendLambda-Prod`** (`ap-south-1` Mumbai) · DynamoDB on-demand · Magic-link auth (SES + DDB session tokens via Shared Backend Hub) · S3 `ap-south-1` · SES `ap-south-1` · EventBridge · Cloudflare wildcard DNS · Paddle MoR. CDK-per-idea only; no console edits. Provisioned concurrency=1 only during paid-ads 14-day window; 0 outside. SES sandbox-exit filed Day 1. Paddle webhook idempotency via DDB `PutItem ConditionExpression: attribute_not_exists(paddle_event_id)`. Paddle verify + magic-link auth helper routed via **Shared Go Backend Hub** (no duplicated infra per mandate 5).

## Tools / Services / Infra

| Layer | Service | Purpose | Idle cost |
|---|---|---|---|
| Landing | Netlify | `sopruns.asoasis.tech` | $0 (free tier) |
| DNS | Cloudflare | Wildcard DNS | $0 |
| Compute | AWS Lambda Go `SOPRunsBackendLambda-Prod` (ap-south-1) | API (PWA mobile web) (single function, all routes) | $0 |
| Data | AWS DynamoDB (on-demand) | Orgs, checklists, runs, evidence | $0 |
| Auth | Magic-link (SES + DDB sessions) via Shared Hub | Passwordless ops-admin + field-worker auth | $0 |
| Storage | AWS S3 (ap-south-1) | Step photos (EXIF-stripped) | $0 |
| Email | AWS SES (ap-south-1) | Magic-link + missed-run alerts | $0 |
| Schedule | AWS EventBridge | Daily/weekly schedule fan-out (06:00 local) | $0 |
| Payments | Paddle (MoR) | Checkout + webhooks | $0 (pay-on-sale) |
| Geo | Browser Geolocation API | PWA geo check-in | $0 |

### AWS / Backend Contract

- AWS / Backend Status: AWS used in v1.
- Lambda Topology: Single Lambda. `SOPRunsBackendLambda-Prod` owns sync, async, webhook, and scheduled handlers unless this plan documents a hard exception.
- IAM / Policy JSON: Managed in IaC only; no manual JSON is required in this plan unless a manual-setup section below explicitly overrides it.

| Type | Exact AWS name | Purpose | Notes |
|---|---|---|---|
| API Gateway | `SOPRunsApi-Prod` | HTTP entrypoint for app/backend traffic | Keep one HTTP API per product unless WebSocket is explicitly required |
| Lambda | `SOPRunsBackendLambda-Prod` | Primary backend compute | Single function, all routes/handlers by default |
| IAM role | `SOPRuns-BackendLambda-ProdRole` | Lambda execution role | Least privilege via CDK / IaC |
| IAM policy | `SOPRuns-BackendLambda-ProdPolicy` | Inline/managed policy attached to the Lambda role | Keep JSON in IaC unless manual setup is explicitly called out |
| CloudWatch log group | `/aws/lambda/SOPRunsBackendLambda-Prod` | Runtime logs | Set retention in IaC; raise only for compliance-heavy products |
| DynamoDB | `SOPRuns-Org_v1` | Primary application table | Use `SOPRuns-<TablePurpose>_v1` for any extra tables |
| S3 bucket | `sopruns-primary-prod` | Primary object storage bucket | Use prefixes inside the bucket unless the plan explicitly requires multiple buckets |
| EventBridge | `SOPRuns-Scheduler-Prod` | Scheduled / cron-driven triggers | Keep schedule names purpose-specific if more than one exists |
| SES identity | `sopruns.asoasis.tech` | Outbound/inbound email identity | Use domain identity unless the plan explicitly needs a mailbox identity |

## 1. Data Model & CDK

- **Region pin:** all AWS services in `ap-south-1` Mumbai (DPDP compliance).
- **CDK template:** `sop-runs-saas-stack` per mandate 5a — `cdk deploy` / `cdk destroy` only; no console edits.
- **Entities:** Org, Checklist, Run, Step, Evidence
- **DDB single-table access-pattern doc** (THIS is the pre-coding access-pattern doc per mandate 5a guardrail 7): `PK=ORG#{id}` `SK=CL#{clId}`; runs `SK=CL#{clId}#RUN#{runId}`; evidence `SK=RUN#{runId}#STEP#{n}`. **GSI1:** `PK=ORG#{id}` `SK=DUE#{yyyymmdd}` (today's). **GSI2:** `PK=USER#{uid}` `SK=ASSIGNED#{yyyymmdd}` (mobile feed).
- **Lambda endpoints (single function `SOPRunsBackendLambda-Prod`, Go, ap-south-1):** `POST /checklists`, `POST /schedules`, `POST /runs/{id}/start`, `POST /runs/{id}/steps/{n}/check` (photo+geo), `POST /runs/{id}/photos`, `GET /runs/{id}/evidence.pdf`, `GET /orgs/{id}/runs`
- **Auth:** Magic-link email (SES → DDB session tokens, 30-day rolling). Multi-seat via `tenant_id` + `user_id` + `role` (ops-admin | field-worker) on session row. Google OAuth optional post-PMF via Shared Hub.
- **Extra AWS:** S3 `ap-south-1` (step photos, EXIF-stripped, geo); SES `ap-south-1` (missed-run alert); EventBridge (daily/weekly schedule fan-out 06:00 local)
- **Shared Go Backend Hub:** Paddle verify + magic-link auth helper (SES+DDB sessions) routed via Shared Hub (no per-SaaS duplication).
- **Paddle webhook idempotency:** handler uses `PutItem` with `ConditionExpression: attribute_not_exists(paddle_event_id)` on idempotency table.
- **Provisioned concurrency:** set to 1 only during active 14-day Google Ads window; reset to 0 outside.
- **SES sandbox-exit:** filed day 1 for `sopruns.asoasis.tech` sending domain (24-hr AWS lead).
- **3rd-party:** none (PWA mobile web; geolocation via browser)

## 2. MVP Scope & Paddle Pricing

**MVP slice:**
- Admin builds checklist (steps + photo/sig/geo required)
- Assign to user + schedule (daily/weekly)
- Mobile-web check-in (geo + photo)
- Audit log
- % compliance dashboard
- CSV export + single-click compliance PDF (wedge)

**Out of MVP:** Native app; offline mode; Slack/Teams notif; branching logic; IoT sensor; gamification

**Paddle pricing (refreshed 15 Apr 2026):**
- **Starter $9/mo** · 1 location · 3 users (new — beats free Google Forms at sub-psych threshold)
- **Solo $19/mo** · 5 users (signal-test tier; fragile vs $0 Google Forms)
- **Team $49/mo** · 25 users (best-fit; matches Jolt entry band)
- **Business $149/mo** · 100 users (ceiling anchor)
- 14-d trial.

**First-paying-user target:** Day 24 from UNLOCK
**Signal-test CTA:** Free-trial — "Build first SOP in 5 min"

## 3. Competitive Moat & Differentiation

**What we're building:** A micro-priced PWA compliance tool that gives SMB ops managers a single-click audit-ready PDF with geotagged photo evidence and timestamps — the one thing Google Forms + WhatsApp cannot produce — at 1/3 the price of SafetyCulture.

| Factor | SOP Runs | vs SafetyCulture (iAuditor) | vs Process Street | vs Manifestly |
|--------|----------|----------------------------|-------------------|---------------|
| **Entry price** | $9/mo flat (3 users) | Free tier (10 users) → $24/user/mo Premium | $15/user/mo Pro (no free plan) | $8/user/mo flat |
| **5-user cost** | $19/mo flat | $120/mo ($24×5) | $75/mo ($15×5) | $40/mo ($8×5) |
| **25-user cost** | $49/mo flat | $600/mo ($24×25) | $375/mo ($15×25) | $200/mo ($8×25) |
| **Photo + geo evidence** | Core v1 — geotagged EXIF-stripped photos per step | Yes — native app, offline, mature | No — file upload only, no geo capture | No — attachment only, no geo |
| **Compliance PDF export** | Single-click audit PDF with photo + geo + timestamp evidence trail | Yes — polished PDF/Word reports | PDF export but no geo/photo evidence chain | Basic checklist export, no evidence PDF |
| **Mobile experience** | PWA (no app store install; camera + GPS via browser) | Native iOS + Android app (offline, superior) | Web-first; mobile apps exist but buggy | Web-only; no native mobile app |
| **Offline mode** | Not in v1 (PWA limitation) | Yes — full offline + sync | No | No |
| **Scheduling** | Daily/weekly via EventBridge | Yes — advanced recurring + reminders | Yes — conditional logic + scheduling | Yes — recurring checklists |
| **Setup complexity** | Magic-link invite → build SOP in 5 min | Template library + onboarding flow; complex for SMB | Workflow builder; learning curve | Simple but web-only |
| **Price** | **$9–$149/mo flat** (per-location/team, not per-user) | **$0–$24/user/mo** (scales linearly with headcount) | **$15/user/mo** (no free tier) | **$8/user/mo** (cheapest per-user) |

**Why we win:**
- **Per-team pricing vs per-user pricing:** At 25 users our $49/mo is 12× cheaper than SafetyCulture ($600/mo) and 7.5× cheaper than Process Street ($375/mo). Frontline-heavy SMBs (restaurants, clinics, gyms) have 10-30 field workers — per-user pricing kills them.
- **Compliance PDF wedge is narrow but defensible:** Google Forms + WhatsApp cannot produce a single-click geotagged evidence PDF. This is the only feature that justifies paying vs free alternatives. SafetyCulture does this too, but at 12× the cost for a 25-person team.
- **Zero-install PWA:** No app store approval, no MDM, no device management. Manager texts a magic link → worker opens browser → starts checklist. Friction-to-first-run is under 2 minutes vs SafetyCulture's app install + account creation flow.

> [!warning] **Honest moat assessment:** SafetyCulture has native offline, mature mobile apps, $100M+ ARR, and owns every SOP keyword on Google Ads ($8-18 CPC). Our moat is thin — price + simplicity only. This reinforces the recheck council's REWORK verdict: must narrow to ONE vertical with vertical-specific wedge copy to survive the signal test.

## 4. Risk, Integrations & Kill Gates

- **Integrations:** S3 photos, SES, optional Slack OAuth (1 wk post-MVP), QR gen local. PWA + native-thin camera.
- **Legal/Compliance:** Employee photos/location = PII. DPDP/GDPR DPA required. No HIPAA unless healthcare vertical picked.
- **Paddle TOS:** Clean.
- **Ads policy:** Clean (but CPC $8-18 globally — SafetyCulture/Jolt/Connecteam outbidding).
- **AI/OCR (future):** if receipt/signature/meter-photo OCR added post-PMF, route via Shared Hub using **GPT-5 Mini** (per Owner standard). No AI in v1.

**Top 3 failure modes:**
1. **Crowded category** — Jolt / SafetyCulture / Trainual / SweetProcess / Tallyfy / Process Street own mindshare. Hard to differentiate in 14 d.
2. **Free alt cannibalization** — Google Forms + Sheets + WhatsApp photos = $0 and mobile-native; ChatGPT now generates SOP docs on demand.
3. Frontline-worker adoption hard without native app (PWA camera flaky on older Android). Manager-buyer + worker-user split = activation trap.

**Idea kill gate:** Kill if Day-14 worker-task-completion rate <40%. Kill if CPC >$15 (SafetyCulture outbids). Kill if trial→paid <1.5% by Day 21.

## 5. Council Synthesis

**15 Apr 2026 3-agent recheck: REWORK.** Score demoted 21 → 18/25 (ME 5→4, Dem 4→3, Dist 4→3) on cannibalization (free Google Forms + ChatGPT-generated SOPs) + incumbent CPC outbidding (SafetyCulture/Jolt) + no statutory urgency driver. Impl plan mandate-5a edits applied but build remains locked below build-gate. Re-entry path: Owner picks ONE vertical (restaurants OR clinics OR gyms) with vertical-specific keywords + pricing and re-scores. See [[analysis/sop_runs_recheck_council_3agent_2026-04-15]].

---
**Refs:** [[ACTION_PLAN_SAAS]] · [[saas/saas_ideas]] · [[analysis/saas_queue_50_council_5agent_2026-04-14]] · [[analysis/sop_runs_recheck_council_3agent_2026-04-15]]
