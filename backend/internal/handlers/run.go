package handlers

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
	"github.com/asoasis/sopruns-backend/internal/storage"
)

// POST /runs/{runId}/start
func HandleStartRun(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, runID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}

	// We need to find the run — scan GSI2 for the user's runs today
	today := time.Now().Format("2006-01-02")
	runs, err := db.ListRunsByUser(ctx, session.UserID, today)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "internal error"}), nil
	}

	var run *models.Run
	for i, r := range runs {
		if r.ID == runID {
			run = &runs[i]
			break
		}
	}
	if run == nil {
		return jsonResp(404, models.APIResponse{Error: "run not found or not assigned to you"}), nil
	}

	now := time.Now()
	run.Status = models.RunStatusInProgress
	run.StartedAt = &now

	if err := db.UpdateRun(ctx, *run); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to start run"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: run}), nil
}

// POST /runs/{runId}/steps/{n}/check
func HandleCheckStep(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, runID, stepNumStr string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}

	stepNum, err := strconv.Atoi(stepNumStr)
	if err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid step number"}), nil
	}
	log.Printf("HandleCheckStep: runID=%s, stepNum=%d", runID, stepNum)

	var body models.CheckStepRequest
	if err := parseJSON(req.Body, &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}

	// Upload photo if present
	var photoKey string
	if body.PhotoBase64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(body.PhotoBase64)
		if err == nil && len(decoded) > 0 {
			photoKey, err = storage.UploadPhoto(ctx, session.OrgID, runID, stepNum, decoded, "image/jpeg")
			if err != nil {
				log.Printf("HandleCheckStep: photo upload failed: %v", err)
			} else {
				log.Printf("HandleCheckStep: photo uploaded: %s", photoKey)
			}
		} else if err != nil {
			log.Printf("HandleCheckStep: base64 decode failed: %v", err)
		}
	}

	ev := models.StepEvidence{
		RunID:     runID,
		OrgID:     session.OrgID,
		StepNum:   stepNum,
		PhotoKey:  photoKey,
		Latitude:  body.Latitude,
		Longitude: body.Longitude,
		Notes:     body.Notes,
		CheckedAt: time.Now(),
		CheckedBy: session.UserID,
	}
	if err := db.CreateStepEvidence(ctx, ev); err != nil {
		log.Printf("HandleCheckStep: failed to save step evidence: %v", err)
		return jsonResp(500, models.APIResponse{Error: "failed to save step evidence"}), nil
	}
	log.Printf("HandleCheckStep: evidence saved")

	// Update run progress — find the run to update done steps
	today := time.Now().Format("2006-01-02")
	runs, _ := db.ListRunsByUser(ctx, session.UserID, today)
	for _, r := range runs {
		if r.ID == runID {
			r.DoneSteps++
			if r.DoneSteps >= r.TotalSteps {
				r.Status = models.RunStatusCompleted
				now := time.Now()
				r.CompletedAt = &now
			}
			_ = db.UpdateRun(ctx, r)
			break
		}
	}

	return jsonResp(200, models.APIResponse{Success: true, Data: ev}), nil
}

// GET /runs/{runId}
func HandleGetRun(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, runID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}

	// List evidence for this run
	evidence, _ := db.ListStepEvidence(ctx, session.OrgID, runID)

	// Find the run from user feed
	today := time.Now().Format("2006-01-02")
	runs, _ := db.ListRunsByUser(ctx, session.UserID, today)
	var run *models.Run
	for i, r := range runs {
		if r.ID == runID {
			run = &runs[i]
			break
		}
	}

	// Fetch the checklist itself so we have the steps
	var checklist *models.Checklist
	if run != nil {
		checklist, _ = db.GetChecklist(ctx, session.OrgID, run.ChecklistID)
	}

	return jsonResp(200, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"run":       run,
			"evidence":  evidence,
			"checklist": checklist,
		},
	}), nil
}

// GET /orgs/{orgId}/runs
func HandleListRuns(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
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
	return jsonResp(200, models.APIResponse{Success: true, Data: runs}), nil
}



// GET /me/feed
func HandleFeed(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}

	today := time.Now().Format("2006-01-02")
	runs, err := db.ListRunsByUser(ctx, session.UserID, today)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to fetch feed"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: runs}), nil
}

// GET /me/history
func HandleHistory(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}

	runs, err := db.ListRunsByUserHistory(ctx, session.UserID)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to fetch history"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: runs}), nil
}

// HandleSchedulerFanout is called by EventBridge to create daily runs.
func HandleSchedulerFanout(ctx context.Context) error {
	// This would scan all orgs, find active schedules, and create Run rows.
	// For now, log that it was triggered.
	fmt.Println("EventBridge scheduler fanout triggered")
	// TODO: Implement full fan-out logic
	return nil
}
