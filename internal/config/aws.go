package config

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/google/uuid"
)

type Aws struct {
	config  AWSConfig
	session *session.Session
}

var awsClient *Aws

func InitAWS() {
	conf := GetAWS()
	awsConfig := &aws.Config{
		Region:      aws.String(conf.DefaultRegion),
		Credentials: credentials.NewStaticCredentials(conf.AccessKeyID, conf.SecretAccessKey, ""),
	}

	// Support S3-compatible storage (e.g. Linode, MinIO) via custom endpoint
	if endpoint := os.Getenv("AWS_S3_ENDPOINT"); endpoint != "" {
		awsConfig.Endpoint = aws.String(endpoint)
		// Force path-style if configured (common for S3-compatible storage)
		if os.Getenv("AWS_S3_FORCE_PATH_STYLE") == "true" {
			awsConfig.S3ForcePathStyle = aws.Bool(true)
		}
	}

	var err error
	awsSession, err := session.NewSession(awsConfig)
	if err != nil {
		panic(err)
	}

	awsClient = &Aws{
		config:  conf,
		session: awsSession,
	}
}

func GetAwsClient() *Aws {
	return awsClient
}

func (a *Aws) UploadFile(directory string, fileHeader *multipart.FileHeader) (string, string, error) {
	if awsClient == nil {
		return "", "", errors.New("aws not initialized")
	}

	path := directory + "/" + uuid.New().String() + "." + getFileExtension(fileHeader.Filename)

	file, err := fileHeader.Open()
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", "", err
	}

	input := &s3manager.UploadInput{
		Bucket:      aws.String(a.config.Bucket),
		Key:         aws.String(path),
		Body:        bytes.NewReader(fileBytes),
		ContentType: aws.String(fileHeader.Header.Get("Content-Type")),
	}

	uploader := s3manager.NewUploader(a.session)
	output, err := uploader.Upload(input)
	if err != nil {
		return "", "", err
	}

	return path, output.Location, nil
}

func (a *Aws) UploadFromMultipart(directory string, anyFile *multipart.FileHeader) (string, string, error) {
	// Open the file
	file, err := anyFile.Open()
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	// Read file content into []byte
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", "", err
	}

	return a.UploadFromBytes(directory, anyFile.Filename, fileBytes)
}

func (a *Aws) UploadFromBytes(directory, filename string, fileBytes []byte) (string, string, error) {
	if awsClient == nil {
		return "", "", errors.New("aws not initialized")
	}

	extension := getFileExtension(filename)
	path := directory + "/" + uuid.New().String() + "." + extension
	contentType := ""

	input := &s3manager.UploadInput{
		Bucket:      aws.String(a.config.Bucket),
		Key:         aws.String(path),
		Body:        bytes.NewReader(fileBytes),
		ContentType: aws.String(contentType),
	}

	uploader := s3manager.NewUploader(a.session)
	output, err := uploader.Upload(input)
	if err != nil {
		return "", "", err
	}

	return path, output.Location, nil
}

func (a *Aws) GetFileTemporaryUrl(path string) (string, error) {
	svc := s3.New(a.session)
	req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(a.config.Bucket),
		Key:    aws.String(path),
	})
	urlStr, err := req.Presign(time.Hour * 24)
	if err != nil {
		return "", err
	}
	return urlStr, nil
}

func GenerateFileUrl(path string) (string, error) {
	conf := GetAwsClient()
	svc := s3.New(conf.session)
	req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(conf.config.Bucket),
		Key:    aws.String(path),
	})
	urlStr, err := req.Presign(time.Hour * 24)
	if err != nil {
		return "", err
	}
	return urlStr, nil

}

func getFileExtension(str string) string {
	return str[strings.LastIndex(str, ".")+1:]
}
