package service

import (
	"context"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"github.com/example/ssh-script-manager/internal/domain"
	"github.com/example/ssh-script-manager/internal/repository"
	"github.com/example/ssh-script-manager/internal/sshclient"
	"github.com/example/ssh-script-manager/internal/templates"
	"github.com/google/uuid"
)

type CreateService struct {
	repo            *repository.Repository
	sshFactory      *sshclient.Factory
	templates       *templates.Repository
	callbackURL     string
	callbackToken   string
	agentBinaryPath string
	remoteAgentDir  string
	remoteScriptDir string
}

func NewCreateService(
	repo *repository.Repository,
	sshFactory *sshclient.Factory,
	templates *templates.Repository,
	callbackURL, callbackToken, agentBinaryPath, remoteAgentDir, remoteScriptDir string,
) *CreateService {
	return &CreateService{
		repo: repo, sshFactory: sshFactory, templates: templates,
		callbackURL: callbackURL, callbackToken: callbackToken,
		agentBinaryPath: agentBinaryPath, remoteAgentDir: remoteAgentDir,
		remoteScriptDir: remoteScriptDir,
	}
}

func (s *CreateService) Create(ctx context.Context, req domain.CreateRequest) (domain.CreateResponse, error) {
	if err := validate(req); err != nil {
		return domain.CreateResponse{}, err
	}

	templateData, err := s.templates.Get(req.Template)
	if err != nil {
		return domain.CreateResponse{}, err
	}

	agentBinary, err := os.ReadFile(s.agentBinaryPath)
	if err != nil {
		return domain.CreateResponse{}, fmt.Errorf("read agent binary: %w", err)
	}

	client, err := s.sshFactory.Connect(req.Host, req.User, req.Password)
	if err != nil {
		return domain.CreateResponse{}, err
	}
	defer client.Close()

	if _, err := client.Run(ctx, "mkdir -p -- "+shellQuote(s.remoteAgentDir)+" "+shellQuote(s.remoteScriptDir)); err != nil {
		return domain.CreateResponse{}, fmt.Errorf("prepare remote directories: %w", err)
	}

	agentPath := path.Join(s.remoteAgentDir, "agent")
	if err := client.Upload(ctx, agentPath, agentBinary, 0755); err != nil {
		return domain.CreateResponse{}, fmt.Errorf("upload agent: %w", err)
	}

	id := uuid.New()
	name := id.String() + ".sh"
	scriptPath := path.Join(s.remoteScriptDir, name)

	if err := client.Upload(ctx, scriptPath, templateData, 0755); err != nil {
		return domain.CreateResponse{}, fmt.Errorf("upload script: %w", err)
	}

	config := fmt.Sprintf(
		"CALLBACK_URL=%s\nCALLBACK_TOKEN=%s\nSCRIPT_DIR=%s\n",
		shellEscapeValue(s.callbackURL),
		shellEscapeValue(s.callbackToken),
		shellEscapeValue(s.remoteScriptDir),
	)
	configPath := path.Join(s.remoteAgentDir, "agent.env")
	if err := client.Upload(ctx, configPath, []byte(config), 0600); err != nil {
		return domain.CreateResponse{}, fmt.Errorf("upload agent config: %w", err)
	}

	// Run the agent under nohup. The agent itself installs the audit watch.
	cmd := fmt.Sprintf(
		"nohup env $(cat %s) %s >/tmp/script-monitor-agent.log 2>&1 </dev/null &",
		shellQuote(configPath),
		shellQuote(agentPath),
	)
	if _, err := client.Run(ctx, cmd); err != nil {
		_, _ = client.Run(context.Background(), "rm -f -- "+shellQuote(scriptPath))
		return domain.CreateResponse{}, fmt.Errorf("start agent: %w", err)
	}

	machine, err := s.repo.GetOrCreateMachine(ctx, req.Host, req.User)
	if err != nil {
		_, _ = client.Run(context.Background(), "rm -f -- "+shellQuote(scriptPath))
		return domain.CreateResponse{}, fmt.Errorf("save machine: %w", err)
	}

	now := time.Now().UTC()
	script := domain.Script{
		ID: id, MachineID: machine.ID, Name: name, Path: scriptPath,
		Template: req.Template, User: req.User, CreatedAt: now,
	}

	if err := s.repo.CreateScript(ctx, script); err != nil {
		_, _ = client.Run(context.Background(), "rm -f -- "+shellQuote(scriptPath))
		return domain.CreateResponse{}, fmt.Errorf("save script: %w", err)
	}

	return domain.CreateResponse{ScriptID: id, ScriptPath: scriptPath, CreatedAt: now}, nil
}

func validate(req domain.CreateRequest) error {
	if strings.TrimSpace(req.Host) == "" || strings.TrimSpace(req.User) == "" || req.Password == "" {
		return fmt.Errorf("host, user and password are required")
	}
	if req.Template != "template1" && req.Template != "template2" {
		return fmt.Errorf("template must be template1 or template2")
	}
	return nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func shellEscapeValue(s string) string {
	return strings.ReplaceAll(s, "'", "'\\''")
}
