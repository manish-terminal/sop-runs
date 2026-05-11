package email

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	sestypes "github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var sesClient *ses.Client
var senderEmail string

func Init() error {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-south-1"))
	if err != nil {
		return fmt.Errorf("unable to load SDK config: %w", err)
	}
	sesClient = ses.NewFromConfig(cfg)
	senderEmail = os.Getenv("SENDER_EMAIL")
	if senderEmail == "" {
		senderEmail = "noreply@sopruns.asoasis.tech"
	}
	return nil
}

// SendMagicLink sends a magic-link login email.
func SendMagicLink(ctx context.Context, toEmail, token string) error {
	baseURL := os.Getenv("APP_BASE_URL")
	if baseURL == "" {
		baseURL = "https://sopruns.asoasis.tech"
	}
	link := fmt.Sprintf("%s/auth/verify?token=%s", baseURL, token)

	subject := "Your SOP Runs Login Link"
	body := fmt.Sprintf(`Hi,

Click the link below to log in to SOP Runs:

%s

This link expires in 15 minutes. If you didn't request this, you can ignore this email.

— SOP Runs Team`, link)

	_, err := sesClient.SendEmail(ctx, &ses.SendEmailInput{
		Source: aws.String(senderEmail),
		Destination: &sestypes.Destination{
			ToAddresses: []string{toEmail},
		},
		Message: &sestypes.Message{
			Subject: &sestypes.Content{Data: aws.String(subject)},
			Body: &sestypes.Body{
				Text: &sestypes.Content{Data: aws.String(body)},
			},
		},
	})
	return err
}

// SendMissedRunAlert sends an alert when a run is missed.
func SendMissedRunAlert(ctx context.Context, toEmail, checklistTitle, dueDate string) error {
	subject := fmt.Sprintf("Missed SOP Run: %s", checklistTitle)
	body := fmt.Sprintf(`A scheduled SOP run was missed:

Checklist: %s
Due Date: %s

Please follow up with the assigned team member.

— SOP Runs Team`, checklistTitle, dueDate)

	_, err := sesClient.SendEmail(ctx, &ses.SendEmailInput{
		Source: aws.String(senderEmail),
		Destination: &sestypes.Destination{
			ToAddresses: []string{toEmail},
		},
		Message: &sestypes.Message{
			Subject: &sestypes.Content{Data: aws.String(subject)},
			Body: &sestypes.Body{
				Text: &sestypes.Content{Data: aws.String(body)},
			},
		},
	})
	return err
}
