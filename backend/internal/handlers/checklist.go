package handlers

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
)

// POST /orgs/{orgId}/checklists
func HandleCreateChecklist(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	var body models.CreateChecklistRequest
	if err := parseJSON(req.Body, &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}
	if body.Title == "" || len(body.Steps) == 0 {
		return jsonResp(400, models.APIResponse{Error: "title and at least one step required"}), nil
	}

	// Ensure step numbers are sequential
	for i := range body.Steps {
		body.Steps[i].Number = i + 1
	}

	now := time.Now()
	cl := models.Checklist{
		ID:        newID(),
		OrgID:     orgID,
		Title:     body.Title,
		Steps:     body.Steps,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.CreateChecklist(ctx, cl); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to create checklist"}), nil
	}
	return jsonResp(201, models.APIResponse{Success: true, Data: cl}), nil
}

// GET /orgs/{orgId}/checklists
func HandleListChecklists(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	cls, err := db.ListChecklists(ctx, orgID)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to list checklists"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: cls}), nil
}

// GET /orgs/{orgId}/checklists/{clId}
func HandleGetChecklist(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID, clID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	cl, err := db.GetChecklist(ctx, orgID, clID)
	if err != nil || cl == nil {
		return jsonResp(404, models.APIResponse{Error: "checklist not found"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: cl}), nil
}

// PUT /orgs/{orgId}/checklists/{clId}
func HandleUpdateChecklist(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID, clID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	cl, err := db.GetChecklist(ctx, orgID, clID)
	if err != nil || cl == nil {
		return jsonResp(404, models.APIResponse{Error: "checklist not found"}), nil
	}

	var body models.CreateChecklistRequest
	if err := parseJSON(req.Body, &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}
	if body.Title != "" {
		cl.Title = body.Title
	}
	if len(body.Steps) > 0 {
		for i := range body.Steps {
			body.Steps[i].Number = i + 1
		}
		cl.Steps = body.Steps
	}
	cl.UpdatedAt = time.Now()

	if err := db.UpdateChecklist(ctx, *cl); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to update checklist"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: cl}), nil
}

// DELETE /orgs/{orgId}/checklists/{clId}
func HandleDeleteChecklist(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID, clID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}
	if err := db.DeleteChecklist(ctx, orgID, clID); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to delete checklist"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true}), nil
}
