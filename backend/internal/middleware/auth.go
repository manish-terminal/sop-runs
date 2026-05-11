package middleware

import (
	"context"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/models"
)

type contextKey string

const SessionKey contextKey = "session"

// ExtractSession reads the Authorization header (Bearer token) and validates the session.
func ExtractSession(ctx context.Context, req events.APIGatewayV2HTTPRequest) (*models.Session, error) {
	authHeader := req.Headers["authorization"]
	token := ""
	if authHeader != "" {
		token = strings.TrimPrefix(authHeader, "Bearer ")
		token = strings.TrimSpace(token)
	}

	// Fallback to query parameter for file downloads (e.g. CSV exports)
	if token == "" {
		token = req.QueryStringParameters["token"]
	}

	if token == "" {
		return nil, nil
	}
	return db.GetSession(ctx, token)
}

// RequireAuth is a helper that returns an error response if no session is found.
func RequireAuth(session *models.Session) *events.APIGatewayV2HTTPResponse {
	if session == nil {
		return &events.APIGatewayV2HTTPResponse{
			StatusCode: 401,
			Body:       `{"success":false,"error":"unauthorized"}`,
			Headers:    map[string]string{"Content-Type": "application/json"},
		}
	}
	return nil
}

// RequireRole checks if the session role matches the required role.
func RequireRole(session *models.Session, role models.UserRole) *events.APIGatewayV2HTTPResponse {
	if errResp := RequireAuth(session); errResp != nil {
		return errResp
	}
	if session.Role != role {
		return &events.APIGatewayV2HTTPResponse{
			StatusCode: 403,
			Body:       `{"success":false,"error":"forbidden: insufficient role"}`,
			Headers:    map[string]string{"Content-Type": "application/json"},
		}
	}
	return nil
}

// RequireOrgAccess checks that the session belongs to the given org.
func RequireOrgAccess(session *models.Session, orgID string) *events.APIGatewayV2HTTPResponse {
	if errResp := RequireAuth(session); errResp != nil {
		return errResp
	}
	if session.OrgID != orgID {
		return &events.APIGatewayV2HTTPResponse{
			StatusCode: 403,
			Body:       `{"success":false,"error":"forbidden: org mismatch"}`,
			Headers:    map[string]string{"Content-Type": "application/json"},
		}
	}
	return nil
}
