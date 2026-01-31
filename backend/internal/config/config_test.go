package config

import (
	"testing"
)

func TestValidateJWTSecret(t *testing.T) {
	tests := []struct {
		name      string
		secret    string
		env       string
		wantError bool
	}{
		{
			name:      "valid secret in development",
			secret:    "this-is-a-valid-secret-key-32chars",
			env:       "development",
			wantError: false,
		},
		{
			name:      "too short secret",
			secret:    "short",
			env:       "development",
			wantError: true,
		},
		{
			name:      "valid production secret",
			secret:    "Th1s-Is-A-V3ry-S3cur3-Pr0duct10n-K3y!",
			env:       "production",
			wantError: false,
		},
		{
			name:      "weak secret in production",
			secret:    "secretsecretsecretsecretsecretsec",
			env:       "production",
			wantError: true,
		},
		{
			name:      "repetitive pattern in production",
			secret:    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			env:       "production",
			wantError: true,
		},
		{
			name:      "no character variety in production",
			secret:    "abcdefghijklmnopqrstuvwxyzabcdef",
			env:       "production",
			wantError: true, // Only lowercase, no other classes
		},
		{
			name:      "good entropy in production",
			secret:    "MyS3cur3P@ssw0rd-With-G00d-Entr0py!",
			env:       "production",
			wantError: false,
		},
		{
			name:      "PROD environment",
			secret:    "Th1s-Is-A-V3ry-S3cur3-Pr0duct10n-K3y!",
			env:       "PROD",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJWTSecret(tt.secret, tt.env)
			if (err != nil) != tt.wantError {
				t.Errorf("validateJWTSecret() error = %v, wantError = %v", err, tt.wantError)
			}
		})
	}
}

func TestHasMinimumEntropy(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		want   bool
	}{
		{
			name:   "good entropy - all classes",
			secret: "MyP@ssw0rd123!",
			want:   true,
		},
		{
			name:   "only lowercase",
			secret: "onlylowercase",
			want:   false,
		},
		{
			name:   "only uppercase",
			secret: "ONLYUPPERCASE",
			want:   false,
		},
		{
			name:   "lower and upper only",
			secret: "LowerAndUpper",
			want:   false,
		},
		{
			name:   "lower, upper, digit - meets all requirements",
			secret: "LowerUpperDigit123",
			want:   true, // 3 classes + 14 unique characters
		},
		{
			name:   "lower, upper, digit - not enough unique chars",
			secret: "LowerUpper123",
			want:   false, // 3 classes but only 10 unique characters
		},
		{
			name:   "repetitive pattern - low unique chars",
			secret: "aaaaaaaaaaaa",
			want:   false, // Only 1 unique character
		},
		{
			name:   "mixed but few unique",
			secret: "Aa1!Aa1!Aa1!",
			want:   false, // Only 4 unique characters
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasMinimumEntropy(tt.secret)
			if got != tt.want {
				t.Errorf("hasMinimumEntropy(%q) = %v, want %v", tt.secret, got, tt.want)
			}
		})
	}
}
