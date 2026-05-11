package handlers

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/middleware"
	"github.com/asoasis/sopruns-backend/internal/models"
)

// GET /orgs/{orgId}/dashboard
func HandleDashboard(ctx context.Context, req events.APIGatewayV2HTTPRequest, session *models.Session, orgID string) (events.APIGatewayV2HTTPResponse, error) {
	if errResp := middleware.RequireOrgAccess(session, orgID); errResp != nil {
		return *errResp, nil
	}
	if errResp := middleware.RequireRole(session, models.RoleOpsAdmin); errResp != nil {
		return *errResp, nil
	}

	// Build trend data for last 30 days
	trend := make([]models.DayCompliance, 0, 30)
	totalRuns := 0
	completedRuns := 0
	missedRuns := 0
	inProgressRuns := 0

	for i := 29; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		runs, err := db.ListRunsByOrg(ctx, orgID, date)
		if err != nil {
			continue
		}

		dayTotal := len(runs)
		dayCompleted := 0
		for _, r := range runs {
			switch r.Status {
			case models.RunStatusCompleted:
				dayCompleted++
				completedRuns++
			case models.RunStatusMissed:
				missedRuns++
			case models.RunStatusInProgress:
				inProgressRuns++
			}
		}
		totalRuns += dayTotal

		pct := 0.0
		if dayTotal > 0 {
			pct = float64(dayCompleted) / float64(dayTotal) * 100
		}
		trend = append(trend, models.DayCompliance{
			Date:      date,
			Total:     dayTotal,
			Completed: dayCompleted,
			Pct:       pct,
		})
	}

	overallPct := 0.0
	if totalRuns > 0 {
		overallPct = float64(completedRuns) / float64(totalRuns) * 100
	}

	resp := models.DashboardResponse{
		TotalRuns:      totalRuns,
		CompletedRuns:  completedRuns,
		MissedRuns:     missedRuns,
		InProgressRuns: inProgressRuns,
		CompliancePct:  overallPct,
		Trend:          trend,
	}

	return jsonResp(200, models.APIResponse{Success: true, Data: resp}), nil
}
