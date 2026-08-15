package cmd

import "testing"

type deaconRespawnConfigurerStub struct {
	remainSession string
	remainOn      bool
	hookSession   string
}

func (s *deaconRespawnConfigurerStub) SetRemainOnExit(session string, on bool) error {
	s.remainSession = session
	s.remainOn = on
	return nil
}

func (s *deaconRespawnConfigurerStub) SetAutoRespawnHook(session string) error {
	s.hookSession = session
	return nil
}

func TestEnableDeaconAutoRespawn(t *testing.T) {
	stub := &deaconRespawnConfigurerStub{}

	if err := enableDeaconAutoRespawn(stub, "hq-deacon"); err != nil {
		t.Fatalf("enableDeaconAutoRespawn() error = %v", err)
	}
	if stub.remainSession != "hq-deacon" || !stub.remainOn {
		t.Errorf("SetRemainOnExit(%q, %v), want (%q, true)", stub.remainSession, stub.remainOn, "hq-deacon")
	}
	if stub.hookSession != "hq-deacon" {
		t.Errorf("SetAutoRespawnHook(%q), want %q", stub.hookSession, "hq-deacon")
	}
}
