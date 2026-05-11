package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3Client *s3.Client
var bucketName string

func Init() error {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-south-1"))
	if err != nil {
		return fmt.Errorf("unable to load SDK config: %w", err)
	}
	s3Client = s3.NewFromConfig(cfg)
	bucketName = os.Getenv("BUCKET_NAME")
	if bucketName == "" {
		bucketName = "sopruns-primary-prod"
	}
	return nil
}

// UploadPhoto uploads photo bytes to S3 and returns the key.
func UploadPhoto(ctx context.Context, orgID, runID string, stepNum int, data []byte, contentType string) (string, error) {
	key := fmt.Sprintf("evidence/%s/%s/step-%d.jpg", orgID, runID, stepNum)
	_, err := s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("s3 upload failed: %w", err)
	}
	return key, nil
}

// GetPhoto downloads a photo from S3.
func GetPhoto(ctx context.Context, key string) ([]byte, string, error) {
	out, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, "", err
	}
	defer out.Body.Close()
	data, err := io.ReadAll(out.Body)
	if err != nil {
		return nil, "", err
	}
	ct := "image/jpeg"
	if out.ContentType != nil {
		ct = *out.ContentType
	}
	return data, ct, nil
}
