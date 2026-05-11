package handlers

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/email"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
)

// POST /orgs/{orgId}/users — Invite user
func HandleInviteUser(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	var body models.InviteUserRequest
	if err := parseJSON(req.Body, &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}
	if body.Email == "" || body.Name == "" {
		return jsonResp(400, models.APIResponse{Error: "email and name are required"}), nil
	}
	if body.Role == "" {
		body.Role = models.RoleFieldWorker
	}

	user := models.User{
		ID:        newID(),
		OrgID:     orgID,
		Email:     body.Email,
		Name:      body.Name,
		Role:      body.Role,
		Active:    true,
		CreatedAt: time.Now(),
	}
	if err := db.CreateUser(ctx, user); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to create user"}), nil
	}

	// Send magic link to the invited user
	token := generateToken()
	sess := models.Session{
		Token:     token,
		UserID:    user.ID,
		OrgID:     orgID,
		Role:      user.Role,
		Email:     user.Email,
		ExpiresAt: time.Now().Add(24 * time.Hour),
		CreatedAt: time.Now(),
	}
	_ = db.CreateSession(ctx, sess)
	_ = email.SendMagicLink(ctx, user.Email, token)

	return jsonResp(201, models.APIResponse{Success: true, Data: user}), nil
}

// GET /orgs/{orgId}/users — List users
func HandleListUsers(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	users, err := db.ListUsers(ctx, orgID)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to list users"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true, Data: users}), nil
}

// DELETE /orgs/{orgId}/users/{userId}
func HandleDeleteUser(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID, userID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}
	if err := db.DeleteUser(ctx, orgID, userID); err != nil {
		return jsonResp(500, models.APIResponse{Error: "failed to delete user"}), nil
	}
	return jsonResp(200, models.APIResponse{Success: true}), nil
}
