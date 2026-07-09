package s3

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Storage struct {
	client          *s3.Client
	presignedClient *s3.PresignClient
	bucket          string
	endpoint        string
	publicEndpoint  string
}

func NewS3Storage(bucket, region, endpoint, publicEndpoint, accessKey, secretKey string, useSSL bool) (*S3Storage, error) {
	creds := credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")

	var optFns []func(*config.LoadOptions) error
	optFns = append(optFns, config.WithRegion(region))
	optFns = append(optFns, config.WithCredentialsProvider(creds))

	cfg, err := config.LoadDefaultConfig(context.Background(), optFns...)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %w", err)
	}

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	})

	presignedClient := s3.NewPresignClient(s3Client)

	// Ensure the bucket exists (for MinIO or local testing)
	if endpoint != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = s3Client.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(bucket),
		})
	}

	return &S3Storage{
		client:          s3Client,
		presignedClient: presignedClient,
		bucket:          bucket,
		endpoint:        endpoint,
		publicEndpoint:  publicEndpoint,
	}, nil
}

func (s *S3Storage) Upload(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload object to S3: %w", err)
	}

	return key, nil
}

func (s *S3Storage) GetPresignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	req, err := s.presignedClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, func(o *s3.PresignOptions) {
		o.Expires = ttl
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	urlStr := req.URL

	if s.publicEndpoint != "" {
		// Try parsing the URLs to replace the scheme and host robustly
		u, err := url.Parse(urlStr)
		if err == nil {
			pubUrl, err := url.Parse(s.publicEndpoint)
			if err == nil {
				u.Scheme = pubUrl.Scheme
				u.Host = pubUrl.Host
				urlStr = u.String()
			}
		}

		// Fallback/extra safety string replacements (e.g. for strings containing 'minio:9000')
		if strings.Contains(urlStr, "minio:9000") {
			urlStr = strings.Replace(urlStr, "http://minio:9000", s.publicEndpoint, 1)
			urlStr = strings.Replace(urlStr, "https://minio:9000", s.publicEndpoint, 1)
		}
		if s.endpoint != "" && strings.Contains(urlStr, s.endpoint) {
			urlStr = strings.Replace(urlStr, s.endpoint, s.publicEndpoint, 1)
		}
	}

	return urlStr, nil
}

