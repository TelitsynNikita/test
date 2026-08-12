package service

import (
	"testing"

	"github.com/example/ssh-script-manager/internal/domain"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     domain.CreateRequest
		wantErr bool
	}{
		{"valid", domain.CreateRequest{Host: "127.0.0.1", User: "root", Password: "secret", Template: "template1"}, false},
		{"missing host", domain.CreateRequest{User: "root", Password: "secret", Template: "template1"}, true},
		{"missing password", domain.CreateRequest{Host: "127.0.0.1", User: "root", Template: "template1"}, true},
		{"bad template", domain.CreateRequest{Host: "127.0.0.1", User: "root", Password: "secret", Template: "other"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validate(tt.req); (got != nil) != tt.wantErr {
				t.Fatalf("validate() error = %v, wantErr=%v", got, tt.wantErr)
			}
		})
	}
}
