package models

import (
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

type S3Config struct {
	Bucket    *string
	Region    *string
	Prefix    *string
	AwsConfig *aws.Config
}

type S3Service struct {
	S3Config *S3Config
}

func s3ObjectKey(prefix, key *string) *string {
	if prefix != nil {
		key := *prefix + "/" + *key
		return &key
	}
	return key
}
func (s3_svc *S3Service) GetObject(templateKey *string) ([]byte, error) {
	// Fetch JSON schema from S3
	sessions := session.Must(session.NewSession(s3_svc.S3Config.AwsConfig))
	svc := s3.New(sessions)
	templateKey = s3ObjectKey(s3_svc.S3Config.Prefix, templateKey)

	fmt.Printf("getting object with key: %s\n", *templateKey)

	s3InputData := &s3.GetObjectInput{
		Bucket: s3_svc.S3Config.Bucket,
		Key:    aws.String(*templateKey),
	}
	s3Schema, err := svc.GetObject(s3InputData)
	if err != nil {
		return nil, fmt.Errorf("s3 get object error: %w", err)
	}
	defer s3Schema.Body.Close()

	// Read schema content from S3
	bodyBytes, err := io.ReadAll(s3Schema.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading schema from S3: %w", err)
	}
	fmt.Println("Schema successfully retrieved from S3!")
	return bodyBytes, nil
}
