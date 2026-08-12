package handler

import (
	"context"
	"testing"

	"github.com/example/ssh-script-manager/internal/domain"
	"github.com/google/uuid"
)

type fakeCreateService struct {
	called bool
}

func (f *fakeCreateService) Create(_ context.Context, req domain.CreateRequest) (domain.CreateResponse, error) {
	f.called = true
	return domain.CreateResponse{
		ScriptID: uuid.New(),
		ScriptPath: "/opt/script-monitor/scripts/test.sh",
	}, nil
}

func TestCreateHandlerRoutes(t *testing.T) {
	fake := &fakeCreateService{}
	h := NewCreateHandler(fake)
	if h.Routes() == nil {
		t.Fatal("routes must not be nil")
	}
}
