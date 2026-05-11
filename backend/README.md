# SOP Runs — Backend API

Single Go Lambda (`SOPRunsBackendLambda-Prod`) handling all API routes.  
Region: `ap-south-1` (Mumbai) · Auth: Magic-link (SES + DDB sessions) · DB: DynamoDB single-table

---

## DynamoDB Access Patterns

| Entity | PK | SK | Purpose |
|--------|----|----|---------|
| Org | `ORG#{orgId}` | `META` | Org profile |
| User | `ORG#{orgId}` | `USER#{userId}` | User within org |
| Checklist | `ORG#{orgId}` | `CL#{clId}` | Checklist definition |
| Schedule | `ORG#{orgId}` | `SCHED#{schedId}` | Recurring schedule |
| Run | `ORG#{orgId}` | `CL#{clId}#RUN#{runId}` | Single execution of a checklist |
| Step Evidence | `ORG#{orgId}` | `RUN#{runId}#STEP#{n}` | Evidence for a step (photo, geo, ts) |
| Session | `SESSION#{token}` | `META` | Auth session token |

**GSI1** — `GSI1PK=ORG#{orgId}` `GSI1SK=DUE#{yyyymmdd}` → Today's scheduled runs  
**GSI2** — `GSI2PK=USER#{userId}` `GSI2SK=ASSIGNED#{yyyymmdd}` → Mobile feed (my tasks today)

---

## Endpoints

### Auth

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `POST` | `/auth/magic-link` | Public | Send a magic-link email to a registered user. Input: `{ email }`. Sends SES email with a tokenised URL. |
| `POST` | `/auth/verify` | Public | Verify the magic-link token and create a 30-day session. Input: `{ token }`. Returns: `{ sessionToken, user }`. |
| `POST` | `/auth/logout` | Any | Destroy session. Deletes session row from DDB. |
| `GET` | `/auth/me` | Any | Return the current user profile and org from the session token. |

### Orgs

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `POST` | `/orgs` | Public | Create a new org (during onboarding). Auto-creates the first user as `ops-admin`. Input: `{ name, adminEmail }`. |
| `GET` | `/orgs/{orgId}` | ops-admin | Get org details. |
| `PUT` | `/orgs/{orgId}` | ops-admin | Update org settings. |

### Users

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `POST` | `/orgs/{orgId}/users` | ops-admin | Invite a user (sends magic-link). Input: `{ email, name, role }`. Role: `ops-admin` or `field-worker`. |
| `GET` | `/orgs/{orgId}/users` | ops-admin | List all users in the org. |
| `DELETE` | `/orgs/{orgId}/users/{userId}` | ops-admin | Remove a user from the org. |

### Checklists

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `POST` | `/orgs/{orgId}/checklists` | ops-admin | Create a new checklist. Input: `{ title, steps: [{ title, requirePhoto, requireGeo, requireSignature }] }`. |
| `GET` | `/orgs/{orgId}/checklists` | ops-admin | List all checklists for the org. |
| `GET` | `/orgs/{orgId}/checklists/{clId}` | Any | Get a single checklist with all steps. |
| `PUT` | `/orgs/{orgId}/checklists/{clId}` | ops-admin | Update a checklist (title, steps). |
| `DELETE` | `/orgs/{orgId}/checklists/{clId}` | ops-admin | Delete a checklist. |

### Schedules

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `POST` | `/orgs/{orgId}/schedules` | ops-admin | Assign a checklist to user(s) on a recurring schedule. Input: `{ checklistId, assignedTo: [userId], frequency: "daily"|"weekly", dayOfWeek?: 0-6 }`. |
| `GET` | `/orgs/{orgId}/schedules` | ops-admin | List all schedules. |
| `PUT` | `/orgs/{orgId}/schedules/{schedId}` | ops-admin | Update a schedule. |
| `DELETE` | `/orgs/{orgId}/schedules/{schedId}` | ops-admin | Delete a schedule. |

### Runs

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `POST` | `/runs/{runId}/start` | field-worker | Start a run. Records start time and GPS. |
| `POST` | `/runs/{runId}/steps/{n}/check` | field-worker | Complete step `n`. Input: multipart with `photo` (file), `latitude`, `longitude`, `notes`. Strips EXIF from photo, uploads to S3, writes evidence row. |
| `GET` | `/runs/{runId}` | Any | Get run details including all completed steps. |
| `GET` | `/orgs/{orgId}/runs` | ops-admin | List runs for the org. Supports query params: `?from=yyyy-mm-dd&to=yyyy-mm-dd&status=pending|in_progress|completed&checklistId=xxx`. |

### Evidence & Exports

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `GET` | `/runs/{runId}/evidence.pdf` | ops-admin | Generate and download a single-click compliance PDF with photo + geo + timestamp evidence trail. |
| `GET` | `/orgs/{orgId}/runs/export.csv` | ops-admin | Export runs as CSV. Supports same query filters as list runs. |

### Dashboard

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `GET` | `/orgs/{orgId}/dashboard` | ops-admin | Compliance stats: total runs, completed, missed, % compliance, trend over last 30 days. |

### Mobile Feed

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `GET` | `/me/feed` | field-worker | Today's assigned runs for the logged-in worker. Uses GSI2 (`USER#{userId}`, `ASSIGNED#{today}`). |

### Internal (EventBridge)

| Trigger | Description |
|---------|-------------|
| EventBridge daily cron (06:00) | Fan-out: query all active schedules, create `Run` rows for today's date, write GSI1/GSI2 entries. |

---

## Project Structure

```
backend/
├── main.go                    # Lambda entry, router init
├── go.mod / go.sum
├── README.md
└── internal/
    ├── router/
    │   └── router.go          # HTTP method+path routing
    ├── middleware/
    │   └── auth.go            # Session validation middleware
    ├── handlers/
    │   ├── auth.go            # /auth/* handlers
    │   ├── org.go             # /orgs/* handlers
    │   ├── user.go            # /orgs/{orgId}/users/* handlers
    │   ├── checklist.go       # /orgs/{orgId}/checklists/* handlers
    │   ├── schedule.go        # /orgs/{orgId}/schedules/* handlers
    │   ├── run.go             # /runs/* handlers
    │   ├── evidence.go        # PDF + CSV export handlers
    │   ├── dashboard.go       # /orgs/{orgId}/dashboard handler
    │   └── feed.go            # /me/feed handler
    ├── models/
    │   └── models.go          # All data structs
    ├── db/
    │   └── dynamo.go          # DynamoDB client + CRUD helpers
    ├── storage/
    │   └── s3.go              # S3 upload/download helpers
    └── email/
        └── ses.go             # SES magic-link + alert emails
```

## Build

```bash
# Local build
go build -o bootstrap main.go

# Cross-compile for Lambda (ARM64)
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap main.go
```
