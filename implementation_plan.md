# Frontend Implementation Plan: SOP Runs

This document is a highly detailed, page-by-page implementation guide for the SOP Runs Next.js frontend. It incorporates STRICT premium operational SaaS design guidelines to ensure the UI feels trustworthy, operational, premium, fast, mobile-first, and audit-grade.

## 1. Architectural Overview

- **Framework:** Next.js (App Router), React, TypeScript.
- **Styling:** Vanilla CSS (no Tailwind), utilizing CSS Modules (`page.module.css`) and a global design system (`globals.css`).
- **State Management:** React Context for Auth State (`AuthContext`), storing the `sessionToken`, `role`, and `orgId`.
- **Form Handling:** Controlled components with native HTML5 validation.
- **PWA Capabilities:** The app must be fully responsive, feeling like a native app on mobile (installable, offline shell, smooth navigation).

---

## 2. STRICT Core Design System & Rules

The design language should resemble Linear, Stripe Dashboard, Notion, modern logistics software, and the Uber Driver app. **Clarity over decoration.**

### Color System
Use ONLY these colors. Never introduce random accent colors. Keep UI mostly neutral.
- **Primary:** `#2563EB` (Use ONLY for primary buttons, active states, progress indicators, links)
- **Secondary:** `#0F172A`
- **Success:** `#16A34A` (Use ONLY for completed/success states)
- **Warning:** `#F59E0B` (Use ONLY for warnings/pending states)
- **Danger:** `#DC2626` (Use ONLY for destructive actions, failed runs, errors)
- **Background:** `#F8FAFC`
- **Surface:** `#FFFFFF`
- **Alternate Surface:** `#F1F5F9`
- **Border:** `#E2E8F0`
- **Text Primary:** `#0F172A`
- **Text Secondary:** `#475569`
- **Text Muted:** `#94A3B8`

### Typography
- **Fonts:** Inter, system-ui, sans-serif.
- **Rules:** Must feel modern, operational, and readable. Never use decorative, futuristic, or condensed fonts.

### Spacing & Sizing
- **Spacing Scale:** `4px`, `8px`, `12px`, `16px`, `24px`, `32px`, `48px`. (Never use random spacing values).
- **Border Radius:** Small (`12px`), Medium (`16px`), Large (`20px`). (Never use sharp corners or giant bubble radiuses).

### Shadows, Gradients & Glassmorphism
- **Shadows:** Subtle enterprise shadows ONLY (e.g., `box-shadow: 0 1px 2px rgba(0,0,0,0.04), 0 4px 12px rgba(0,0,0,0.06)`). No neon glows or huge blur shadows.
- **Glassmorphism:** Allowed ONLY for the login card and onboarding modal. Never use in data-heavy screens, tables, or worker flows.
- **Gradients:** Allowed ONLY in the landing page hero and CTA banners (`linear-gradient(135deg, #2563EB 0%, #4F46E5 100%)`). Never use inside dashboards, cards, or worker screens.

### Components
- **Buttons:** Primary buttons must be solid blue, white text, medium shadow, height >= 48px. Worker app buttons height >= 56px.
- **Inputs:** Height 52px, border-radius 14px. Highly readable, clear borders, visible focus states.
- **Cards:** White backgrounds, subtle borders, moderate padding, calm layout (border-radius 20px). Never overcrowd.
- **Tables:** Sticky headers, hover states (`background: #EFF6FF`), soft borders, large row height. Premium and easy to scan.
- **Sidebar:** Dark background (`#0F172A`), premium feel, minimal navigation with clear active states and subtle hover.

### Animation & Accessibility
- **Animation:** Subtle, fast (150ms–250ms), purposeful (fade, slight scale, hover transitions). No bouncing or excessive page transitions.
- **Accessibility:** Must support keyboard navigation, visible focus states, ARIA labels, and high contrast.

---

## 3. Core Layouts & Routing Strategy

We use Next.js Route Groups to separate experiences:
1. `(public)`: Landing, login, onboarding.
2. `(worker)`: Mobile-first PWA for `field-worker`.
3. `(admin)`: Desktop-first dashboard for `ops-admin`.

### `AuthContext` (Global State)
- **State:** `user`, `token`, `isLoading`.
- **On Mount:** Checks `localStorage` for `sessionToken`. If present, calls `GET /auth/me`. If fails (401), clears token.
- **Functions:** `login(token, user)`, `logout()` (calls `POST /auth/logout` and clears storage).

---

## 4. Page-by-Page Specifications

### A. Public & Auth Pages

#### 1. Landing Page (`/`)
- **Visuals:** High-converting SaaS landing page. Hero section with approved gradient background. Clear value prop.
- **Actions:** "Log In" button and "Get Started".

#### 2. Login Page (`/login`)
- **Visuals:** Centered glassmorphic card (the only place allowed). Minimalist input field (52px height).
- **Actions:** Enter email, click "Send Magic Link". Shows success state.
- **API:** `POST /auth/magic-link`.

#### 3. Magic Link Verification (`/auth/verify`)
- **Visuals:** Full-screen loading spinner, subtle text "Verifying your link...".
- **Logic:** Reads `?token=...`, calls `POST /auth/verify`. Redirects based on role (`/admin/dashboard` or `/worker/feed`).

#### 4. Onboarding - Create Org (`/onboarding`)
- **Visuals:** Two-step wizard in a glassmorphic modal.
- **Actions:** Submits name/company to create org. Redirects to `/login`.
- **API:** `POST /orgs`.

---

### B. Field Worker App (Mobile-First PWA)

*Worker UX is the MOST important part. Design for tired workers, outdoors, bright sunlight, one-handed use. Use sticky bottom nav, safe-area support. NEVER overload screens.*

#### 1. Worker Feed (`/worker/feed`)
- **Visuals:** List of cards for assigned checklists. White background cards, subtle borders. Status badges using strict colors (Warning orange for pending/progress, Success green for completed).
- **Actions:** Tap a Pending/In Progress card (large tap target) to navigate.
- **API:** `GET /me/feed`.

#### 2. Run Execution (`/worker/run/[runId]`)
- **Rules:** Only ONE primary action per screen. Minimal text, high contrast.
- **Visuals:** 
  1. Progress bar (blue)
  2. Step title (large text)
  3. Instructions
  4. Photo capture (giant button >= 56px)
  5. GPS status
  6. Notes textarea (52px height)
  7. Complete button (giant solid blue button >= 56px)
- **Logic:** 
  - `GET /runs/{runId}` on load. If pending, auto-call `POST /runs/{runId}/start`.
  - Photo uses `<input type="file" accept="image/*" capture="environment" />`.
  - GPS uses `navigator.geolocation.getCurrentPosition`.
  - Submit calls `POST /runs/{runId}/steps/{n}/check`.
- **Post-Action:** Moves to next step. Completing the run redirects to feed.

---

### C. Ops Admin Dashboard (Desktop-First)

*Calm, executive, operational. Dark sidebar `#0F172A`. White cards `#FFFFFF`. Background `#F8FAFC`.*

#### 1. Dashboard Overview (`/admin/dashboard`)
- **Visuals:** Clean KPI cards (Total, Completed, Missed) with subtle shadows. Simple, high-contrast bar/line chart for 30-day trend.
- **API:** `GET /orgs/{orgId}/dashboard`.

#### 2. Checklists Management (`/admin/checklists`)
- **Visuals:** Premium table with sticky headers, `#EFF6FF` hover states, soft borders. "Create Checklist" solid blue primary button.
- **API:** `GET /orgs/{orgId}/checklists`, `DELETE /orgs/{orgId}/checklists/{clId}`.

#### 3. Checklist Builder (`/admin/checklists/new` and `/admin/checklists/[clId]`)
- **Visuals:** Simple list builder. Input for Title (52px height). Step blocks with toggles for Photo/Location. Generous whitespace (24px/32px spacing).
- **API:** `POST /orgs/{orgId}/checklists`, `PUT /orgs/{orgId}/checklists/{clId}`.

#### 4. Team / Users (`/admin/users`)
- **Visuals:** Scannable table of users. "Invite User" button opens a clean white modal (NO glassmorphism here).
- **API:** `GET /orgs/{orgId}/users`, `POST /orgs/{orgId}/users`, `DELETE /orgs/{orgId}/users/{userId}`.

#### 5. Schedules (`/admin/schedules`)
- **Visuals:** Table showing checklist assignments and frequency.
- **API:** `GET /orgs/{orgId}/schedules`, `POST /orgs/{orgId}/schedules`.

#### 6. Audit Log & Runs (`/admin/runs`)
- **Visuals:** Master table of historical runs. Filters at top. Clicking a row opens a detail view with a "Download PDF Evidence" link.
- **API:** `GET /orgs/{orgId}/runs`, `GET /runs/{runId}`, `GET /orgs/{orgId}/runs/export.csv`, `GET /runs/{runId}/evidence.pdf`.

---

## 5. Helper Functions & Utilities (`/lib/api.ts`)

```typescript
const BASE_URL = process.env.NEXT_PUBLIC_API_URL;

export async function fetchAPI(endpoint: string, options: RequestInit = {}) {
  const token = localStorage.getItem('sessionToken');
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
    ...options.headers,
  };

  const response = await fetch(`${BASE_URL}${endpoint}`, { ...options, headers });
  const data = await response.json();
  
  if (!response.ok || !data.success) {
    throw new Error(data.error || 'API Request Failed');
  }
  return data.data; 
}
```

## 6. Development Workflow for the Junior Dev

1. **Setup global CSS:** Transcribe all the strict colors, spacing, and border-radius rules into CSS custom properties in `globals.css`.
2. **Build `lib/api.ts` & `AuthContext`.**
3. **Build the Auth Flow:** `/login`, `/auth/verify`, `/onboarding` (using the allowed glassmorphism and gradients).
4. **Build the Admin Dashboard Skeleton:** Create the dark sidebar (`#0F172A`) and alternate surface background (`#F1F5F9` / `#F8FAFC`).
5. **Implement Admin Pages:** Build the premium tables and clean cards.
6. **Build the Worker PWA:** Create the mobile layout with giant buttons, sticky bottom nav, and high-contrast simple steps.
