package web

import (
	"testing"

	config "github.com/tiredsosha/admin/tools/configurator"
	"github.com/tiredsosha/admin/tools/logger"
)

func TestUpdatePJ(t *testing.T) {
	logger.LogInit(false)
	oldStatus, oldPJ := statusData, config.PJ
	defer func() {
		statusData, config.PJ = oldStatus, oldPJ
	}()

	statusData = Status{Zones: []Zone{{
		ID:     "test",
		Status: map[string]int{"pj_1": 520, "pj_2": 200},
	}}}
	config.PJ = map[string]map[string]string{
		"test": {"pj_1": "127.0.0.1", "pj_2": "none"},
	}

	updatePJ()

	if got := statusData.Zones[0].Status["pj_1"]; got != 200 {
		t.Errorf("reachable projector status = %d, want 200", got)
	}
	if got := statusData.Zones[0].Status["pj_2"]; got != 520 {
		t.Errorf("invalid projector status = %d, want 520", got)
	}
}
