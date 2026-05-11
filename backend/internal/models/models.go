package models

import "time"

// --- Org ---

type Org struct {
	ID        string    `json:"id" dynamodbav:"id"`
	Name      string    `json:"name" dynamodbav:"name"`
	CreatedAt time.Time `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" dynamodbav:"updatedAt"`
}

// --- User ---

type UserRole string

const (
	RoleOpsAdmin    UserRole = "ops-admin"
	RoleFieldWorker UserRole = "field-worker"
)

type User struct {
	ID     string   `json:"id" dynamodbav:"id"`
	OrgID  string   `json:"orgId" dynamodbav:"orgId"`
	Email  string   `json:"email" dynamodbav:"email"`
	Name   string   `json:"name" dynamodbav:"name"`
	Role   UserRole `json:"role" dynamodbav:"role"`
	Active bool     `json:"active" dynamodbav:"active"`

	CreatedAt time.Time `json:"createdAt" dynamodbav:"createdAt"`
}

// --- Session ---

type Session struct {
	Token     string    `json:"token" dynamodbav:"token"`
	UserID    string    `json:"userId" dynamodbav:"userId"`
	OrgID     string    `json:"orgId" dynamodbav:"orgId"`
	Role      UserRole  `json:"role" dynamodbav:"role"`
	Email     string    `json:"email" dynamodbav:"email"`
	ExpiresAt time.Time `json:"expiresAt" dynamodbav:"expiresAt"`
	CreatedAt time.Time `json:"createdAt" dynamodbav:"createdAt"`
}

// --- Checklist ---

type Step struct {
	Number           int    `json:"number" dynamodbav:"number"`
	Title            string `json:"title" dynamodbav:"title"`
	RequirePhoto     bool   `json:"requirePhoto" dynamodbav:"requirePhoto"`
	RequireGeo       bool   `json:"requireGeo" dynamodbav:"requireGeo"`
	RequireSignature bool   `json:"requireSignature" dynamodbav:"requireSignature"`
}

type Checklist struct {
	ID    string `json:"id" dynamodbav:"id"`
	OrgID string `json:"orgId" dynamodbav:"orgId"`
	Title string `json:"title" dynamodbav:"title"`
	Steps []Step `json:"steps" dynamodbav:"steps"`

	CreatedAt time.Time `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" dynamodbav:"updatedAt"`
}

// --- Schedule ---

type Frequency string

const (
	FrequencyDaily  Frequency = "daily"
	FrequencyWeekly Frequency = "weekly"
)

type Schedule struct {
	ID          string    `json:"id" dynamodbav:"id"`
	OrgID       string    `json:"orgId" dynamodbav:"orgId"`
	ChecklistID string    `json:"checklistId" dynamodbav:"checklistId"`
	AssignedTo  []string  `json:"assignedTo" dynamodbav:"assignedTo"` // list of userIds
	Frequency   Frequency `json:"frequency" dynamodbav:"frequency"`
	DayOfWeek   *int      `json:"dayOfWeek,omitempty" dynamodbav:"dayOfWeek,omitempty"` // 0=Sun..6=Sat, only for weekly
	Active      bool      `json:"active" dynamodbav:"active"`

	CreatedAt time.Time `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" dynamodbav:"updatedAt"`
}

// --- Run ---

type RunStatus string

const (
	RunStatusPending    RunStatus = "pending"
	RunStatusInProgress RunStatus = "in_progress"
	RunStatusCompleted  RunStatus = "completed"
	RunStatusMissed     RunStatus = "missed"
)

type Run struct {
	ID          string    `json:"id" dynamodbav:"id"`
	OrgID       string    `json:"orgId" dynamodbav:"orgId"`
	ChecklistID string    `json:"checklistId" dynamodbav:"checklistId"`
	AssignedTo  string    `json:"assignedTo" dynamodbav:"assignedTo"` // userId
	Status      RunStatus `json:"status" dynamodbav:"status"`
	DueDate     string    `json:"dueDate" dynamodbav:"dueDate"` // yyyy-mm-dd
	TotalSteps  int       `json:"totalSteps" dynamodbav:"totalSteps"`
	DoneSteps   int       `json:"doneSteps" dynamodbav:"doneSteps"`

	StartedAt   *time.Time `json:"startedAt,omitempty" dynamodbav:"startedAt,omitempty"`
	CompletedAt *time.Time `json:"completedAt,omitempty" dynamodbav:"completedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt" dynamodbav:"createdAt"`
}

// --- Step Evidence ---

type StepEvidence struct {
	RunID     string  `json:"runId" dynamodbav:"runId"`
	OrgID     string  `json:"orgId" dynamodbav:"orgId"`
	StepNum   int     `json:"stepNum" dynamodbav:"stepNum"`
	PhotoKey  string  `json:"photoKey,omitempty" dynamodbav:"photoKey,omitempty"` // S3 key
	Latitude  float64 `json:"latitude,omitempty" dynamodbav:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty" dynamodbav:"longitude,omitempty"`
	Notes     string  `json:"notes,omitempty" dynamodbav:"notes,omitempty"`

	CheckedAt time.Time `json:"checkedAt" dynamodbav:"checkedAt"`
	CheckedBy string    `json:"checkedBy" dynamodbav:"checkedBy"` // userId
}

// --- API Request/Response types ---

type CreateOrgRequest struct {
	Name       string `json:"name"`
	AdminEmail string `json:"adminEmail"`
	AdminName  string `json:"adminName"`
}

type MagicLinkRequest struct {
	Email string `json:"email"`
}

type VerifyTokenRequest struct {
	Token string `json:"token"`
}

type InviteUserRequest struct {
	Email string   `json:"email"`
	Name  string   `json:"name"`
	Role  UserRole `json:"role"`
}

type CreateChecklistRequest struct {
	Title string `json:"title"`
	Steps []Step `json:"steps"`
}

type CreateScheduleRequest struct {
	ChecklistID string    `json:"checklistId"`
	AssignedTo  []string  `json:"assignedTo"`
	Frequency   Frequency `json:"frequency"`
	DayOfWeek   *int      `json:"dayOfWeek,omitempty"`
}

type StartRunRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type CheckStepRequest struct {
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Notes       string  `json:"notes"`
	PhotoBase64 string  `json:"photoBase64,omitempty"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type DashboardResponse struct {
	TotalRuns      int            `json:"totalRuns"`
	CompletedRuns  int            `json:"completedRuns"`
	MissedRuns     int            `json:"missedRuns"`
	InProgressRuns int            `json:"inProgressRuns"`
	CompliancePct  float64        `json:"compliancePct"`
	Trend          []DayCompliance `json:"trend"`
}

type DayCompliance struct {
	Date      string  `json:"date"`
	Total     int     `json:"total"`
	Completed int     `json:"completed"`
	Pct       float64 `json:"pct"`
}
