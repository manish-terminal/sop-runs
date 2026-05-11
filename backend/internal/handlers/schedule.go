package handlers

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
)

// POST /orgs/{orgId}/schedules
func HandleCreateSchedule(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	var body models.CreateScheduleRequest
	if err := parseJSON(req.Body, &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}
	if body.ChecklistID == "" || len(body.AssignedTo) == 0 || body.Frequency == "" {
		return jsonResp(400, models.APIResponse{Error: "checklistId, assignedTo, and frequency are required"}), nil
	}

	now := time.Now()
	sched := models.Schedule{
		ID:          newID(),
		OrgID:       orgID,
		ChecklistID: body.ChecklistID,
		AssignedTo:  body.AssignedTo,
		Frequency:   body.Frequency,
		DayOfWeek:   body.DayOfWeek,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := db.CreateSchedule(ctx, sched); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to create schedule"}), nil
	}

	// MVP FIX: Immediately generate a run for today so workers can test it immediately
	cl, err := db.GetChecklist(ctx, orgID, body.ChecklistID)
	if err == nil && cl != nil {
		today := now.Format("2006-01-02")
		for _, userID := range body.AssignedTo {
			run := models.Run{
				ID:          newID(),
				OrgID:       orgID,
				ChecklistID: cl.ID,
				AssignedTo:  userID,
				Status:      models.RunStatusPending,
				DueDate:     today,
				TotalSteps:  len(cl.Steps),
				DoneSteps:   0,
			}
			_ = db.CreateRun(ctx, run)
		}
	}

	return jsonResp(201, models.APIResponse{Success: true, Data: sched}), nil
}

// GET /orgs/{orgId}/schedules
func HandleListSchedules(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	scheds, err := db.ListSchedules(ctx, orgID)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to list schedules"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: scheds}), nil
}

// PUT /orgs/{orgId}/schedules/{schedId}
func HandleUpdateSchedule(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID, schedID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	sched, err := db.GetSchedule(ctx, orgID, schedID)
	if err != nil || sched == nil {
		return jsonResp(404, models.APIResponse{Error: "schedule not found"}), nil
	}

	var body models.CreateScheduleRequest
	if err := parseJSON(req.Body, &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}
	if len(body.AssignedTo) > 0 {
		sched.AssignedTo = body.AssignedTo
	}
	if body.Frequency != "" {
		sched.Frequency = body.Frequency
	}
	if body.DayOfWeek != nil {
		sched.DayOfWeek = body.DayOfWeek
	}
	sched.UpdatedAt = time.Now()

	if err := db.UpdateSchedule(ctx, *sched); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to update schedule"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: sched}), nil
}

// DELETE /orgs/{orgId}/schedules/{schedId}
func HandleDeleteSchedule(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID, schedID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}
	if err := db.DeleteSchedule(ctx, orgID, schedID); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to delete schedule"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true}), nil
}
