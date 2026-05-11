package handlers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
)

// POST /orgs — Create a new org (public, onboarding)
func HandleCreateOrg(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var body models.CreateOrgRequest
	if err := parseJSON(req.Body, &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}
	if body.Name == "" || body.AdminEmail == "" {
		return jsonResp(400, models.APIResponse{Error: "name and adminEmail are required"}), nil
	}

	orgID := newID()
	now := time.Now()

	org := models.Org{
		ID:        orgID,
		Name:      body.Name,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.CreateOrg(ctx, org); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to create org"}), nil
	}

	// Create the admin user
	adminName := body.AdminName
	if adminName == "" {
		adminName = "Admin"
	}
	adminUser := models.User{
		ID:        newID(),
		OrgID:     orgID,
		Email:     body.AdminEmail,
		Name:      adminName,
		Role:      models.RoleOpsAdmin,
		Active:    true,
		CreatedAt: now,
	}
	if err := db.CreateUser(ctx, adminUser); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to create admin user"}), nil
	}

	return jsonResp(201, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"org":  org,
			"user": adminUser,
		},
	}), nil
}

// GET /orgs/{orgId}
func HandleGetOrg(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	org, err := db.GetOrg(ctx, orgID)
	if err != nil || org == nil {
		return jsonResp(404, models.APIResponse{Error: "org not found"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: org}), nil
}

// PUT /orgs/{orgId}
func HandleUpdateOrg(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	org, err := db.GetOrg(ctx, orgID)
	if err != nil || org == nil {
		return jsonResp(404, models.APIResponse{Error: "org not found"}), nil
	}

	var updates map[string]interface{}
	if err := json.Unmarshal([]byte(req.Body), &updates); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}
	if name, ok := updates["name"].(string); ok && name != "" {
		org.Name = name
	}
	org.UpdatedAt = time.Now()

	if err := db.UpdateOrg(ctx, *org); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to update org"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: org}), nil
}
