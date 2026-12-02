package services

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"highload-service/models"
	"highload-service/utils"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type IntegrationService struct {
	client     *minio.Client
	bucketName string
}

func NewIntegrationService() (*IntegrationService, error) {
	s3Endpoint := cmp.Or(os.Getenv("S3_ENDPOINT"), "localhost:9000")
	s3AccessKey := cmp.Or(os.Getenv("S3_ACCESS_KEY"), "minioadmin")
	s3SecretKey := cmp.Or(os.Getenv("S3_SECRET_KEY"), "minioadmin")
	s3Bucket := cmp.Or(os.Getenv("S3_BUCKET"), "audit-logs")
	s3UseSSL := strings.EqualFold(os.Getenv("S3_USE_SSL"), "true")

	client, err := minio.New(s3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(s3AccessKey, s3SecretKey, ""),
		Secure: s3UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("Init minio client: %w", err)
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, s3Bucket)
	if err != nil {
		return nil, fmt.Errorf("Check bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, s3Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("Create bucket: %w", err)
		}
	}

	return &IntegrationService{
		client:     client,
		bucketName: s3Bucket,
	}, nil
}

func (s *IntegrationService) WriteAuditLog(action string, userID int) {
	event := models.AuditEvent{
		Timestamp: time.Now(),
		Action:    action,
		UserID:    userID,
	}

	data, err := json.Marshal(event)
	if err != nil {
		utils.HandleErrorAsync("Marshal audit event", err)
		return
	}

	objectName := fmt.Sprintf("%s_user_%d_%d.json", action, userID, time.Now().UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = s.client.PutObject(ctx, s.bucketName, objectName, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: "application/json",
	})
	if err != nil {
		utils.HandleErrorAsync("Put object to S3", err)
	}
}

func (s *IntegrationService) ListAuditObjects(ctx context.Context) ([]string, error) {
	var objects []string
	for obj := range s.client.ListObjects(ctx, s.bucketName, minio.ListObjectsOptions{}) {
		if obj.Err != nil {
			return nil, obj.Err
		}
		objects = append(objects, obj.Key)
	}
	return objects, nil
}
