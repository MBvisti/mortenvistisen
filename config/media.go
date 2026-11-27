package config

import (
	"errors"
	"fmt"

	"github.com/mbvlabs/andurel/pkg/env"
)

type R2 struct {
	AccountID       string
	Bucket          string
	PublicBaseURL   string
	CoverPrefix     string
	AccessKeyID     string
	SecretAccessKey string
	MaxUploadBytes  int64
}

func NewR2() (R2, error) {
	e := env.New()
	cfg := R2{
		AccountID:       e.String("R2_ACCOUNT_ID", ""),
		Bucket:          e.String("R2_BUCKET", "mbv-blog"),
		PublicBaseURL:   e.String("R2_PUBLIC_BASE_URL", "https://media.mortenvistisen.com"),
		CoverPrefix:     e.String("R2_COVER_PREFIX", "covers"),
		AccessKeyID:     e.String("R2_ACCESS_KEY_ID", ""),
		SecretAccessKey: e.String("R2_SECRET_ACCESS_KEY", ""),
		MaxUploadBytes:  e.Int64("R2_MAX_UPLOAD_BYTES", 10<<20),
	}
	if err := e.Err(); err != nil {
		return R2{}, fmt.Errorf("config: R2: %w", err)
	}
	if cfg.MaxUploadBytes <= 0 || cfg.MaxUploadBytes > 1<<30 {
		return R2{}, errors.New("config: R2_MAX_UPLOAD_BYTES must be between 1 byte and 1 GiB")
	}
	if (cfg.AccessKeyID != "" || cfg.SecretAccessKey != "") &&
		(cfg.AccountID == "" || cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "") {
		return R2{}, errors.New("config: R2 uploads require account ID, bucket, access key, and secret access key")
	}
	return cfg, nil
}

func (cfg R2) Enabled() bool { return cfg.AccessKeyID != "" }
