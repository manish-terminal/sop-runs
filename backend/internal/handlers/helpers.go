package handlers

import (
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
)

// jsonResp is a helper to build a JSON API Gateway response.
func jsonResp(status int, body interface{}) events.APIGatewayV2HTTPResponse {
	b, _ := json.Marshal(body)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Body:       string(b),
		Headers: map[string]string{
			"Content-Type":                 "application/json",
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "*",
			"Access-Control-Allow-Headers": "*",
		},
	}
}

// parseJSON is a helper to parse the request body into a struct.
func parseJSON(reqBody string, out interface{}) error {
	return json.Unmarshal([]byte(reqBody), out)
}

// newID generates a short unique ID.
func newID() string {
	return generateToken()[:12]
}
