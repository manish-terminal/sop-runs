package handlers

import (
	"context"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"strings"
	"time"
  "log"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
	"github.com/asoasis/sopruns-backend/internal/storage"
)

// GET /runs/{runId}/evidence.pdf
func HandleEvidencePDF(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, runID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}

	evidence, err := db.ListStepEvidence(ctx, session.OrgID, runID)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to fetch evidence"}), nil
	}

	// Generate a simple text-based compliance report
	// In production, this would use a PDF library (e.g., gofpdf)
	var sb strings.Builder
	sb.WriteString("=== SOP RUNS COMPLIANCE REPORT ===\n\n")
	sb.WriteString(fmt.Sprintf("Run ID: %s\n", runID))
	sb.WriteString(fmt.Sprintf("Org ID: %s\n", session.OrgID))
	sb.WriteString(fmt.Sprintf("Generated: %s\n\n", time.Now().Format(time.RFC3339)))
	sb.WriteString("--- Evidence Trail ---\n\n")

	for _, ev := range evidence {
		sb.WriteString(fmt.Sprintf("Step %d:\n", ev.StepNum))
		sb.WriteString(fmt.Sprintf("  Checked by: %s\n", ev.CheckedBy))
		sb.WriteString(fmt.Sprintf("  Checked at: %s\n", ev.CheckedAt.Format(time.RFC3339)))
		if ev.Latitude != 0 || ev.Longitude != 0 {
			sb.WriteString(fmt.Sprintf("  Location: %.6f, %.6f\n", ev.Latitude, ev.Longitude))
		}
		if ev.PhotoKey != "" {
			sb.WriteString(fmt.Sprintf("  Photo: %s\n", ev.PhotoKey))
		}
		if ev.Notes != "" {
			sb.WriteString(fmt.Sprintf("  Notes: %s\n", ev.Notes))
		}
		sb.WriteString("\n")
	}

	// Return as text for now; a real PDF would use a binary response
	return events.APIGatewayV2HTTPResponse{
		StatusCode: 200,
		Body:       sb.String(),
		Headers: map[string]string{
			"Content-Type":                 "text/plain",
			"Content-Disposition":          fmt.Sprintf("attachment; filename=\"evidence_%s.txt\"", runID),
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "*",
			"Access-Control-Allow-Headers": "*",
		},
	}, nil
}

// GET /orgs/{orgId}/runs/export.csv
func HandleExportCSV(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	date := req.QueryStringParameters["date"]
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	runs, err := db.ListRunsByOrg(ctx, orgID, date)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to list runs"}), nil
	}

	var sb strings.Builder
	w := csv.NewWriter(&sb)

	// Header
	_ = w.Write([]string{"RunID", "ChecklistID", "AssignedTo", "Status", "DueDate", "TotalSteps", "DoneSteps", "StartedAt", "CompletedAt"})

	for _, r := range runs {
		started := ""
		if r.StartedAt != nil {
			started = r.StartedAt.Format(time.RFC3339)
		}
		completed := ""
		if r.CompletedAt != nil {
			completed = r.CompletedAt.Format(time.RFC3339)
		}
		_ = w.Write([]string{
			r.ID, r.ChecklistID, r.AssignedTo,
			string(r.Status), r.DueDate,
			fmt.Sprintf("%d", r.TotalSteps),
			fmt.Sprintf("%d", r.DoneSteps),
			started, completed,
		})
	}
	w.Flush()

	return events.APIGatewayV2HTTPResponse{
		StatusCode: 200,
		Body:       sb.String(),
		Headers: map[string]string{
			"Content-Type":                 "text/csv",
			"Content-Disposition":          fmt.Sprintf("attachment; filename=\"runs_%s_%s.csv\"", orgID, date),
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "*",
			"Access-Control-Allow-Headers": "*",
		},
	}, nil
}

// GET /photos/{key+}
func HandleGetPhoto(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, key string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}

	data, contentType, err := storage.GetPhoto(ctx, key)
	if err != nil {
		log.Printf("HandleGetPhoto: failed to get photo %s: %v", key, err)
		return jsonResp(404, models.APIResponse{Error: "photo not found"}), nil
	}

	// For Lambda, binary data must be base64 encoded
	encoded := base64.StdEncoding.EncodeToString(data)

	return events.APIGatewayV2HTTPResponse{
		StatusCode:      200,
		Body:            encoded,
		IsBase64Encoded: true,
		Headers: map[string]string{
			"Content-Type":                 contentType,
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "*",
			"Access-Control-Allow-Headers": "*",
		},
	}, nil
}
