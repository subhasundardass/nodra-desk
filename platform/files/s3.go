package files

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type S3Config struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
}

type S3Storage struct {
	endpoint  *url.URL
	bucket    string
	region    string
	accessKey string
	secretKey string
	client    *http.Client
}

func NewS3Storage(cfg S3Config, client *http.Client) (*S3Storage, error) {
	endpoint, err := url.Parse(strings.TrimSpace(cfg.Endpoint))
	if err != nil || endpoint == nil || (endpoint.Scheme != "https" && endpoint.Scheme != "http") || endpoint.Host == "" {
		return nil, errors.New("S3 endpoint must be an absolute HTTP or HTTPS URL")
	}
	if endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, errors.New("S3 endpoint must not contain credentials, query, or fragment")
	}
	cfg.Bucket = strings.TrimSpace(cfg.Bucket)
	cfg.Region = strings.TrimSpace(cfg.Region)
	if cfg.Bucket == "" || cfg.Region == "" || strings.TrimSpace(cfg.AccessKey) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, errors.New("S3 bucket, region, access key, and secret key are required")
	}
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Minute}
	}
	return &S3Storage{endpoint: endpoint, bucket: cfg.Bucket, region: cfg.Region, accessKey: cfg.AccessKey, secretKey: cfg.SecretKey, client: client}, nil
}

func (s *S3Storage) objectURL(key string) (*url.URL, error) {
	if s == nil || s.endpoint == nil {
		return nil, errors.New("S3 storage is not initialized")
	}
	parts := strings.Split(key, "/")
	escaped := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.Contains(part, "\\") {
			return nil, errors.New("invalid storage key")
		}
		escaped = append(escaped, url.PathEscape(part))
	}
	u := *s.endpoint
	u.Path = strings.TrimRight(u.Path, "/") + "/" + s.bucket + "/" + strings.Join(parts, "/")
	u.RawPath = strings.TrimRight(s.endpoint.EscapedPath(), "/") + "/" + url.PathEscape(s.bucket) + "/" + strings.Join(escaped, "/")
	return &u, nil
}

func (s *S3Storage) request(ctx context.Context, method, key string, body []byte) (*http.Response, error) {
	u, err := s.objectURL(key)
	if err != nil {
		return nil, err
	}
	payloadHash := sha256.Sum256(body)
	payloadHex := hex.EncodeToString(payloadHash[:])
	now := time.Now().UTC()
	date := now.Format("20060102")
	amzDate := now.Format("20060102T150405Z")
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-amz-content-sha256", payloadHex)
	req.Header.Set("x-amz-date", amzDate)
	s.sign(req, date, amzDate, payloadHex)
	return s.client.Do(req)
}

func (s *S3Storage) sign(req *http.Request, date, amzDate, payloadHash string) {
	canonicalHeaders := "host:" + req.URL.Host + "\n" + "x-amz-content-sha256:" + payloadHash + "\n" + "x-amz-date:" + amzDate + "\n"
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := req.Method + "\n" + req.URL.EscapedPath() + "\n" + req.URL.RawQuery + "\n" + canonicalHeaders + "\n" + signedHeaders + "\n" + payloadHash
	canonicalHash := sha256.Sum256([]byte(canonicalRequest))
	scope := date + "/" + s.region + "/s3/aws4_request"
	stringToSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(canonicalHash[:])
	kDate := hmacSHA256([]byte("AWS4"+s.secretKey), date)
	kRegion := hmacSHA256(kDate, s.region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.accessKey+"/"+scope+", SignedHeaders="+signedHeaders+", Signature="+signature)
}

func hmacSHA256(key []byte, value string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(value))
	return mac.Sum(nil)
}

func (s *S3Storage) Save(ctx context.Context, key string, source io.Reader, maxSize int64) (int64, string, error) {
	if source == nil {
		return 0, "", errors.New("file content is required")
	}
	body, err := io.ReadAll(io.LimitReader(source, maxSize+1))
	if err != nil {
		return 0, "", fmt.Errorf("read file for S3 upload: %w", err)
	}
	if int64(len(body)) > maxSize {
		return 0, "", fmt.Errorf("file exceeds maximum size of %d bytes", maxSize)
	}
	hash := sha256.Sum256(body)
	response, err := s.request(ctx, http.MethodPut, key, body)
	if err != nil {
		return 0, "", fmt.Errorf("upload object to S3: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return 0, "", fmt.Errorf("S3 upload returned HTTP %d", response.StatusCode)
	}
	return int64(len(body)), hex.EncodeToString(hash[:]), nil
}

func (s *S3Storage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	response, err := s.request(ctx, http.MethodGet, key, nil)
	if err != nil {
		return nil, fmt.Errorf("open S3 object: %w", err)
	}
	if response.StatusCode == http.StatusNotFound {
		response.Body.Close()
		return nil, ErrNotFound
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		response.Body.Close()
		return nil, fmt.Errorf("S3 download returned HTTP %d", response.StatusCode)
	}
	return response.Body, nil
}

func (s *S3Storage) Delete(ctx context.Context, key string) error {
	response, err := s.request(ctx, http.MethodDelete, key, nil)
	if err != nil {
		return fmt.Errorf("delete S3 object: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("S3 delete returned HTTP %d", response.StatusCode)
	}
	return nil
}
