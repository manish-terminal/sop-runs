package router

import (
	"context"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/handlers"
	"github.com/asoasis/sopruns-backend/internal/middleware"
)

// Route dispatches the incoming API Gateway request to the correct handler.
func Route(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	method := req.RequestContext.HTTP.Method
	path := req.RawPath

	// Handle OPTIONS preflight
	if method == "OPTIONS" {
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 204,
			Headers: map[string]string{
				"Access-Control-Allow-Origin":  "*",
				"Access-Control-Allow-Methods": "*",
				"Access-Control-Allow-Headers": "*",
			},
		}, nil
	}

	// Extract session for all requests (nil if not authenticated)
	session, _ := middleware.ExtractSession(ctx, req)

	// --- Auth routes (public) ---
	if strings.HasPrefix(path, "/auth/") {
		switch {
		case method == "POST" && path == "/auth/magic-link":
			return handlers.HandleMagicLink(ctx, req)
		case method == "POST" && path == "/auth/verify":
			return handlers.HandleVerifyToken(ctx, req)
		case method == "POST" && path == "/auth/logout":
			return handlers.HandleLogout(ctx, req, session)
		case method == "GET" && path == "/auth/me":
			return handlers.HandleMe(ctx, req, session)
		}
	}

	// --- Org routes ---
	if method == "POST" && path == "/orgs" {
		return handlers.HandleCreateOrg(ctx, req)
	}

	// --- /orgs/{orgId}/* routes ---
	if strings.HasPrefix(path, "/orgs/") {
		parts := strings.Split(strings.TrimPrefix(path, "/orgs/"), "/")
		if len(parts) == 0 {
			return notFound(), nil
		}
		orgID := parts[0]

		// /orgs/{orgId}
		if len(parts) == 1 {
			switch method {
			case "GET":
				return handlers.HandleGetOrg(ctx, req, session, orgID)
			case "PUT":
				return handlers.HandleUpdateOrg(ctx, req, session, orgID)
			}
		}

		// /orgs/{orgId}/users/*
		if len(parts) >= 2 && parts[1] == "users" {
			switch {
			case method == "POST" && len(parts) == 2:
				return handlers.HandleInviteUser(ctx, req, session, orgID)
			case method == "GET" && len(parts) == 2:
				return handlers.HandleListUsers(ctx, req, session, orgID)
			case method == "DELETE" && len(parts) == 3:
				return handlers.HandleDeleteUser(ctx, req, session, orgID, parts[2])
			}
		}

		// /orgs/{orgId}/checklists/*
		if len(parts) >= 2 && parts[1] == "checklists" {
			switch {
			case method == "POST" && len(parts) == 2:
				return handlers.HandleCreateChecklist(ctx, req, session, orgID)
			case method == "GET" && len(parts) == 2:
				return handlers.HandleListChecklists(ctx, req, session, orgID)
			case method == "GET" && len(parts) == 3:
				return handlers.HandleGetChecklist(ctx, req, session, orgID, parts[2])
			case method == "PUT" && len(parts) == 3:
				return handlers.HandleUpdateChecklist(ctx, req, session, orgID, parts[2])
			case method == "DELETE" && len(parts) == 3:
				return handlers.HandleDeleteChecklist(ctx, req, session, orgID, parts[2])
			}
		}

		// /orgs/{orgId}/schedules/*
		if len(parts) >= 2 && parts[1] == "schedules" {
			switch {
			case method == "POST" && len(parts) == 2:
				return handlers.HandleCreateSchedule(ctx, req, session, orgID)
			case method == "GET" && len(parts) == 2:
				return handlers.HandleListSchedules(ctx, req, session, orgID)
			case method == "PUT" && len(parts) == 3:
				return handlers.HandleUpdateSchedule(ctx, req, session, orgID, parts[2])
			case method == "DELETE" && len(parts) == 3:
				return handlers.HandleDeleteSchedule(ctx, req, session, orgID, parts[2])
			}
		}

		// /orgs/{orgId}/runs
		if len(parts) == 2 && parts[1] == "runs" && method == "GET" {
			return handlers.HandleListRuns(ctx, req, session, orgID)
		}

		// /orgs/{orgId}/runs/export.csv
		if len(parts) == 3 && parts[1] == "runs" && parts[2] == "export.csv" && method == "GET" {
			return handlers.HandleExportCSV(ctx, req, session, orgID)
		}

		// /orgs/{orgId}/dashboard
		if len(parts) == 2 && parts[1] == "dashboard" && method == "GET" {
			return handlers.HandleDashboard(ctx, req, session, orgID)
		}
	}

	// --- /runs/{runId}/* routes ---
	if strings.HasPrefix(path, "/runs/") {
		parts := strings.Split(strings.TrimPrefix(path, "/runs/"), "/")
		if len(parts) == 0 {
			return notFound(), nil
		}
		runID := parts[0]

		// /runs/{runId}
		if len(parts) == 1 && method == "GET" {
			return handlers.HandleGetRun(ctx, req, session, runID)
		}

		// /runs/{runId}/start
		if len(parts) == 2 && parts[1] == "start" && method == "POST" {
			return handlers.HandleStartRun(ctx, req, session, runID)
		}

		// /runs/{runId}/steps/{n}/check
		if len(parts) == 4 && parts[1] == "steps" && parts[3] == "check" && method == "POST" {
			return handlers.HandleCheckStep(ctx, req, session, runID, parts[2])
		}

		// /runs/{runId}/evidence.pdf
		if len(parts) == 2 && parts[1] == "evidence.pdf" && method == "GET" {
			return handlers.HandleEvidencePDF(ctx, req, session, runID)
		}
	}

	// --- /me/feed ---
	if path == "/me/feed" && method == "GET" {
		return handlers.HandleFeed(ctx, req, session)
	}

	// --- /me/history ---
	if path == "/me/history" && method == "GET" {
		return handlers.HandleHistory(ctx, req, session)
	}

	// --- /photos/{key+} ---
	if strings.HasPrefix(path, "/photos/") && method == "GET" {
		key := strings.TrimPrefix(path, "/photos/")
		return handlers.HandleGetPhoto(ctx, req, session, key)
	}

	return notFound(), nil
}

func notFound() events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: 404,
		Body:       `{"success":false,"error":"not found"}`,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}
}
