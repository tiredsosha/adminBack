package protocols

import (
	"testing"

	"github.com/tiredsosha/admin/tools/logger"
)

func TestProjectorPingReply(t *testing.T) {
	tests := []struct {
		output string
		want   bool
	}{
		{"Reply from 10.1.0.183: bytes=32 time<1ms TTL=64", true},
		{"Reply from 10.1.0.1: Destination host unreachable.", false},
		{"Request timed out.", false},
	}
	for _, test := range tests {
		if got := hasPingReply([]byte(test.output)); got != test.want {
			t.Errorf("hasPingReply(%q) = %t, want %t", test.output, got, test.want)
		}
	}
}

func TestGetProjectorStatus(t *testing.T) {
	logger.LogInit(false)
	if got := GetProjectorStatus("127.0.0.1"); got != 200 {
		t.Errorf("loopback status = %d, want 200", got)
	}
	if got := GetProjectorStatus("none"); got != 520 {
		t.Errorf("invalid address status = %d, want 520", got)
	}
}
