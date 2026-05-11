package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/email"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
)

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// POST /auth/magic-link
func HandleMagicLink(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var body models.MagicLinkRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}

	user, err := db.GetUserByEmail(ctx, body.Email)
	if err != nil {
		return jsonResp(500, models.APIResponse{Error: "internal error"}), nil
	}
	if user == nil {
		// Return 200 even if not found to prevent email enumeration
		return jsonResp(200, models.APIResponse{Success: true, Data: "If registered, a login link was sent."}), nil
	}

	token := generateToken()
	sess := models.Session{
		Token:     token,
		UserID:    user.ID,
		OrgID:     user.OrgID,
		Role:      user.Role,
		Email:     user.Email,
		ExpiresAt: time.Now().Add(15 * time.Minute), // magic link expiry
		CreatedAt: time.Now(),
	}
	if err := db.CreateSession(ctx, sess); err != nil {
		return jsonResp(500, models.APIResponse{Error: "internal error"}), nil
	}

	err = email.SendMagicLink(ctx, user.Email, token)
	if err != nil {
		log.Printf("SES Error sending magic link to %s: %v", user.Email, err)
	}
	
	// Print link to logs for easy development testing without verifying SES emails
	log.Printf("DEVELOPMENT MAGIC LINK: http://localhost:3000/auth/verify?token=%s", token)

	return jsonResp(200, models.APIResponse{Success: true, Data: "If registered, a login link was sent."}), nil
}

// POST /auth/verify
func HandleVerifyToken(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var body models.VerifyTokenRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return jsonResp(400, models.APIResponse{Error: "invalid request body"}), nil
	}

	sess, err := db.GetSession(ctx, body.Token)
	if err != nil || sess == nil {
		return jsonResp(401, models.APIResponse{Error: "invalid or expired token"}), nil
	}

	// Promote to a 30-day session
	_ = db.DeleteSession(ctx, body.Token)
	newToken := generateToken()
	longSession := models.Session{
		Token:     newToken,
		UserID:    sess.UserID,
		OrgID:     sess.OrgID,
		Role:      sess.Role,
		Email:     sess.Email,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
		CreatedAt: time.Now(),
	}
	if err := db.CreateSession(ctx, longSession); err != nil {
		return jsonResp(500, models.APIResponse{Error: "internal error"}), nil
	}

	return jsonResp(200, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"sessionToken": newToken,
			"userId":       sess.UserID,
			"orgId":        sess.OrgID,
			"role":         sess.Role,
			"email":        sess.Email,
		},
	}), nil
}

// POST /auth/logout
func HandleLogout(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}
	_ = db.DeleteSession(ctx, session.Token)
	return jsonResp(200, models.APIResponse{Success: true}), nil
}

// GET /auth/me
func HandleMe(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireAuth(session); errResp != nil {
		return *errResp, nil
	}
	return jsonResp(200, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"userId": session.UserID,
			"orgId":  session.OrgID,
			"role":   session.Role,
			"email":  session.Email,
		},
	}), nil
}
