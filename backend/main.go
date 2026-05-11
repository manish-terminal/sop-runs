package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/asoasis/sopruns-backend/internal/db"
	"github.com/asoasis/sopruns-backend/internal/email"
	"github.com/asoasis/sopruns-backend/internal/handlers"
	"github.com/asoasis/sopruns-backend/internal/router"
	"github.com/asoasis/sopruns-backend/internal/storage"
)

func init() {
	if err := db.Init(); err != nil {
		log.Fatalf("Failed to init DynamoDB: %v", err)
	}
	if err := storage.Init(); err != nil {
		log.Fatalf("Failed to init S3: %v", err)
	}
	if err := email.Init(); err != nil {
		log.Fatalf("Failed to init SES: %v", err)
	}
}

// HandleRequest is the unified Lambda handler.
// It detects whether the event is from API Gateway or EventBridge and dispatches accordingly.
func HandleRequest(ctx context.Context, rawEvent json.RawMessage) (interface{}, error) {
	// Try to parse as EventBridge event
	var ebEvent struct {
		Source string `json:"source"`
		Type   string `json:"type"`
	}
	if err := json.Unmarshal(rawEvent, &ebEvent); err == nil && ebEvent.Source == "eventbridge.scheduler" {
		fmt.Println("Handling EventBridge scheduler event")
		return nil, handlers.HandleSchedulerFanout(ctx)
	}

	// Otherwise treat as API Gateway V2 HTTP request
	var req events.APIGatewayV2HTTPRequest
	if err := json.Unmarshal(rawEvent, &req); err != nil {
		return nil, fmt.Errorf("failed to parse event: %w", err)
	}

	return router.Route(ctx, req)
}

func main() {
	fmt.Println("Starting SOPRunsBackendLambda-Prod")
	lambda.Start(HandleRequest)
}
