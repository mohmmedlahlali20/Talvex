package application

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/talvex")
	t.Setenv("S3_ENDPOINT", "http://localhost:9000")
	t.Setenv("AWS_REGION", "us-east-1")
	if _, err := loadConfig(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("S3_ENDPOINT", "file:///invalid")
	if _, err := loadConfig(); err == nil {
		t.Fatal("expected configuration error")
	}
}
