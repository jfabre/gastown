package cmd

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/steveyegge/gastown/internal/tmux"
)

type deaconStartupTmuxStub struct {
	calls     []string
	remainErr error
	hookErr   error
	waitErr   error
}

func (s *deaconStartupTmuxStub) NewSessionWithCommandAndEnv(_, _, _ string, _ map[string]string) error {
	s.calls = append(s.calls, "create")
	return nil
}

func (s *deaconStartupTmuxStub) SetRemainOnExit(_ string, _ bool) error {
	s.calls = append(s.calls, "remain")
	return s.remainErr
}

func (s *deaconStartupTmuxStub) SetAutoRespawnHook(_ string) error {
	s.calls = append(s.calls, "hook")
	return s.hookErr
}

func (s *deaconStartupTmuxStub) GetPaneID(_ string) (string, error) {
	s.calls = append(s.calls, "pane")
	return "%0", nil
}

func (s *deaconStartupTmuxStub) SetEnvironment(_, _, _ string) error {
	s.calls = append(s.calls, "environment")
	return nil
}

func (s *deaconStartupTmuxStub) ConfigureGasTownSession(_ string, _ *tmux.Theme, _, _, _ string) error {
	s.calls = append(s.calls, "theme")
	return nil
}

func (s *deaconStartupTmuxStub) WaitForCommand(_ string, _ []string, _ time.Duration) error {
	s.calls = append(s.calls, "wait")
	return s.waitErr
}

func (s *deaconStartupTmuxStub) KillSessionWithProcesses(_ string) error {
	s.calls = append(s.calls, "kill")
	return nil
}

func (s *deaconStartupTmuxStub) AcceptStartupDialogs(_ string) error {
	s.calls = append(s.calls, "dialogs")
	return nil
}

func TestCreateDeaconSessionDoesNotCreateOnPreparationFailure(t *testing.T) {
	stub := &deaconStartupTmuxStub{}
	townRoot := t.TempDir()

	err := createDeaconSession(stub, func() (*deaconStartup, error) {
		return prepareDeaconStartup(
			townRoot,
			townRoot+"/deacon",
			"/config",
			"hq-deacon",
			"missing-deacon-runtime",
			"start patrol",
			func(command string) (string, error) {
				return "", errors.New("not found")
			},
		)
	})

	if err == nil {
		t.Fatal("createDeaconSession() error = nil, want preparation failure")
	}
	if len(stub.calls) != 0 {
		t.Fatalf("tmux calls = %v, want none", stub.calls)
	}
}

func TestCreateDeaconSessionConfiguresRespawnBeforeReadiness(t *testing.T) {
	stub := &deaconStartupTmuxStub{}

	err := createDeaconSession(stub, func() (*deaconStartup, error) {
		return &deaconStartup{
			townRoot:    "/town",
			sessionName: "hq-deacon",
			deaconDir:   "/town/deacon",
			command:     "copilot",
			env:         map[string]string{"GT_AGENT": "copilot"},
		}, nil
	})
	if err != nil {
		t.Fatalf("createDeaconSession() error = %v", err)
	}

	want := []string{"create", "remain", "hook", "pane", "environment", "theme", "wait", "dialogs"}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Fatalf("tmux calls = %v, want %v", stub.calls, want)
	}
}

func TestCreateDeaconSessionStillInstallsHookWhenRemainOnExitFails(t *testing.T) {
	stub := &deaconStartupTmuxStub{remainErr: errors.New("remain failed")}

	err := createDeaconSession(stub, func() (*deaconStartup, error) {
		return &deaconStartup{
			townRoot:    "/town",
			sessionName: "hq-deacon",
			deaconDir:   "/town/deacon",
			command:     "copilot",
			env:         map[string]string{},
		}, nil
	})
	if err != nil {
		t.Fatalf("createDeaconSession() error = %v", err)
	}
	if !reflect.DeepEqual(stub.calls[:3], []string{"create", "remain", "hook"}) {
		t.Fatalf("first tmux calls = %v, want create/remain/hook", stub.calls[:3])
	}
}

func TestCreateDeaconSessionContinuesWhenRespawnHookFails(t *testing.T) {
	stub := &deaconStartupTmuxStub{hookErr: errors.New("hook failed")}

	err := createDeaconSession(stub, func() (*deaconStartup, error) {
		return &deaconStartup{
			townRoot:    "/town",
			sessionName: "hq-deacon",
			deaconDir:   "/town/deacon",
			command:     "copilot",
			env:         map[string]string{},
		}, nil
	})
	if err != nil {
		t.Fatalf("createDeaconSession() error = %v", err)
	}
	if stub.calls[len(stub.calls)-2] != "wait" {
		t.Fatalf("tmux calls = %v, want readiness wait after hook failure", stub.calls)
	}
}

func TestCreateDeaconSessionCleansUpReadinessFailure(t *testing.T) {
	stub := &deaconStartupTmuxStub{waitErr: errors.New("not ready")}

	err := createDeaconSession(stub, func() (*deaconStartup, error) {
		return &deaconStartup{
			townRoot:    "/town",
			sessionName: "hq-deacon",
			deaconDir:   "/town/deacon",
			command:     "copilot",
			env:         map[string]string{},
		}, nil
	})
	if err == nil {
		t.Fatal("createDeaconSession() error = nil, want readiness failure")
	}
	if got := stub.calls[len(stub.calls)-1]; got != "kill" {
		t.Fatalf("last tmux call = %q, want kill; calls = %v", got, stub.calls)
	}
}
