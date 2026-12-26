// Copyright 2026 Sayak Mukhopadhyay
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"os"
	"strings"
	"testing"
)

const dotEnvFixture = `GOLFS_PUBLIC_URL=http://127.0.0.1:8080
GOLFS_DEV_ALLOW_HTTP=true
GOLFS_HTTP_ADDR=127.0.0.1:8080
GOLFS_ADMIN_ADDR=127.0.0.1:9090
GOLFS_GITHUB_APP_CLIENT_ID=test-app
GOLFS_GITHUB_APP_PRIVATE_KEY_PEM="first line\nsecond line"
GOLFS_GITHUB_ALLOWED_INSTALLATION_IDS=123
GOLFS_S3_ENDPOINT=https://objects.example.test
GOLFS_S3_REGION=test-region
GOLFS_S3_BUCKET=file-bucket
AWS_PROFILE=file-profile
`

func isolateConfig(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"GOLFS_PUBLIC_URL", "GOLFS_DEV_ALLOW_HTTP", "GOLFS_HTTP_ADDR", "GOLFS_ADMIN_ADDR",
		"GOLFS_GITHUB_APP_CLIENT_ID", "GOLFS_GITHUB_APP_PRIVATE_KEY_PEM", "GOLFS_GITHUB_ALLOWED_INSTALLATION_IDS",
		"GOLFS_S3_ENDPOINT", "GOLFS_S3_REGION", "GOLFS_S3_BUCKET", "GOLFS_S3_USE_PATH_STYLE",
		"GOLFS_PRESIGN_TTL", "GOLFS_MAX_OBJECT_SIZE", "GOLFS_LOG_LEVEL", "AWS_PROFILE",
	} {
		// Register cleanup before unsetting the variable so the file can supply it.
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}

	// Restore by path because a Windows sandbox can deny the directory
	// handle access that t.Chdir needs during cleanup.
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Fatal(err)
		}
	})
}

func writeDotEnv(t *testing.T, contents string) {
	t.Helper()
	if err := os.WriteFile(".env", []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadWithDotEnv(t *testing.T) {
	isolateConfig(t)
	writeDotEnv(t, dotEnvFixture)
	t.Setenv("GOLFS_S3_BUCKET", "process-bucket")
	t.Setenv("GOLFS_HTTP_ADDR", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GitHubAppPrivateKeyPEM != "first line\nsecond line" {
		t.Error("expected the quoted PEM value to preserve line breaks")
	}
	if cfg.S3Bucket != "process-bucket" {
		t.Error("file overwrote the process bucket")
	}
	if value, set := os.LookupEnv("GOLFS_HTTP_ADDR"); !set || value != "" {
		t.Error("file replaced an explicitly empty listener address")
	}
	if os.Getenv("AWS_PROFILE") != "file-profile" {
		t.Error("file setting unavailable to the AWS SDK")
	}
}

func TestLoadWithoutDotEnv(t *testing.T) {
	isolateConfig(t)
	t.Setenv("GOLFS_PUBLIC_URL", "https://lfs.example.test")
	t.Setenv("GOLFS_GITHUB_APP_CLIENT_ID", "test-app")
	t.Setenv("GOLFS_GITHUB_APP_PRIVATE_KEY_PEM", "test-key")
	t.Setenv("GOLFS_GITHUB_ALLOWED_INSTALLATION_IDS", "123")
	t.Setenv("GOLFS_S3_ENDPOINT", "https://objects.example.test")
	t.Setenv("GOLFS_S3_REGION", "test-region")
	t.Setenv("GOLFS_S3_BUCKET", "process-bucket")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.S3Bucket != "process-bucket" || cfg.AllowHTTP || cfg.HTTPAddress != DefaultHTTPAddress {
		t.Error("expected process settings and normal defaults without a .env file")
	}
}

func TestLoadValidatesDotEnv(t *testing.T) {
	isolateConfig(t)
	writeDotEnv(t, dotEnvFixture)
	t.Setenv("GOLFS_DEV_ALLOW_HTTP", "false")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "GOLFS_PUBLIC_URL must use HTTPS") {
		t.Fatalf("expected HTTP validation error, got %v", err)
	}
}

func TestLoadRejectsMalformedDotEnv(t *testing.T) {
	isolateConfig(t)
	writeDotEnv(t, `GOLFS_GITHUB_APP_PRIVATE_KEY_PEM="private-marker`)
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), ".env") || strings.Contains(err.Error(), "private-marker") {
		t.Fatal("expected an error identifying the malformed file without disclosing its contents")
	}
}

func TestLoadRejectsUnreadableDotEnv(t *testing.T) {
	isolateConfig(t)
	if err := os.Mkdir(".env", 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), ".env") {
		t.Fatal("expected an error identifying the unreadable .env file")
	}
}

func TestLoadRedactsMalformedPublicURL(t *testing.T) {
	isolateConfig(t)
	writeDotEnv(t, strings.Replace(dotEnvFixture, "http://127.0.0.1:8080", "https://user:private-marker@example.test/%zz", 1))
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "GOLFS_PUBLIC_URL") || strings.Contains(err.Error(), "private-marker") {
		t.Fatal("expected an error identifying the malformed URL without disclosing credentials")
	}
}
