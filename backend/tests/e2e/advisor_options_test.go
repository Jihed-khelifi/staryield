package e2e

import (
	"net/http"
	"testing"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
	"github.com/google/uuid"
)

func TestAdminAdvisorOptions(t *testing.T) {
	e := newEnv(t)
	advisor := e.createPsychic(40)
	const path = "/api/v1/admin/psychics/options"
	if status := e.client().call(http.MethodGet, path, nil).status; status != 401 && status != 403 {
		t.Fatal(status)
	}
	advisor.must(403, http.MethodGet, path, nil, nil)
	var result struct {
		Items []map[string]any `json:"items"`
	}
	e.createAdmin().must(200, http.MethodGet, path, nil, &result)
	for _, item := range result.Items {
		if item["id"] != advisor.user.ID.String() {
			continue
		}
		if len(item) != 5 || item["slug"] == nil || item["name"] == nil || item["advisor_commission_percent"] == nil || item["user_status"] != "active" {
			t.Fatal("unexpected advisor projection")
		}
		return
	}
	t.Fatal("advisor missing")
}

func TestCreatorSettingsRejectUnknownPartner(t *testing.T) {
	e := newEnv(t)
	a := e.createAdmin()
	const path = "/api/v1/admin/creators/settings"
	var cur service.CreatorSettingsView
	a.must(200, http.MethodGet, path, nil, &cur)
	in := service.CreatorProgramInput{CreatorProgram: cur.CreatorProgram, Version: &cur.Version}
	in.PartnerAdvisorIDs = []uuid.UUID{domain.NewID()}
	a.stepUp()
	a.must(422, http.MethodPut, path, in, nil)
}
