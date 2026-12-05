package storage

import (
	"context"
	"errors"
	"testing"
)

func TestValidateExternalEndpoint(t *testing.T) {
	cases := []struct {
		endpoint string
		want     error
	}{
		{"http://8.8.8.8", ErrInsecureEndpoint},
		{"ftp://8.8.8.8", ErrInsecureEndpoint},
		{"https://127.0.0.1:3900", ErrPrivateEndpoint},
		{"https://10.0.0.5", ErrPrivateEndpoint},
		{"https://172.18.0.3", ErrPrivateEndpoint},
		{"https://192.168.1.10", ErrPrivateEndpoint},
		{"https://169.254.169.254", ErrPrivateEndpoint},
		{"https://100.64.0.1", ErrPrivateEndpoint},
		{"https://[::1]", ErrPrivateEndpoint},
		{"https://[fd00::1]", ErrPrivateEndpoint},
		{"https://localhost", ErrPrivateEndpoint},
		{"https://8.8.8.8", nil},
	}
	for _, tc := range cases {
		err := ValidateExternalEndpoint(context.Background(), tc.endpoint)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.endpoint, err, tc.want)
		}
	}
}

func TestRefusePrivateDial(t *testing.T) {
	if err := refusePrivate("tcp", "10.0.0.1:443", nil); !errors.Is(err, ErrPrivateEndpoint) {
		t.Fatalf("private dial allowed: %v", err)
	}
	if err := refusePrivate("tcp", "8.8.8.8:443", nil); err != nil {
		t.Fatalf("public dial refused: %v", err)
	}
}
