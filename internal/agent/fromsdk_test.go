package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/heainframework/heain-sdk/core"
	"github.com/heainframework/heain-sdk/heain"
)

// heain-agent 1.2 (heain-core C38): core's 4xx reaches the app as core gave it; anything else stays 502 core_error
func TestFromSDKPassesCoreRefusals(t *testing.T) {
	err := fmt.Errorf("propose: %w", &core.Error{Status: 400, Code: "bad_amount", Message: "params.step_pct must be a finite number ≥ 0 (give a direction)"})
	var ae *apiErr
	if !errors.As(fromSDK(err), &ae) || ae.status != 400 || ae.code != "bad_amount" || ae.msg == "" {
		t.Fatalf("400: %+v", ae)
	}
	if !errors.As(fromSDK(&core.Error{Status: 403}), &ae) || ae.status != 403 || ae.code != "core_refused" {
		t.Fatalf("403 without a code: %+v", ae)
	}
	if !errors.As(fromSDK(&core.Error{Status: 503, Code: "unavailable"}), &ae) || ae.status != http.StatusBadGateway || ae.code != "core_error" {
		t.Fatalf("5xx: %+v", ae)
	}
	if !errors.As(fromSDK(errors.New("dial tcp: refused")), &ae) || ae.status != http.StatusBadGateway {
		t.Fatalf("network: %+v", ae)
	}
}

// heain-agent 1.3 (heain-core C39): GET /v1/broadcasts gives the app the origin core set
func TestBroadcastKeepsOrigin(t *testing.T) {
	var b []heain.Broadcast
	in := `[{"seq":3,"discovery_id":"heain-steward-lesson-1","form":"RAW","payload":{"kind":"steward.lesson"},"origin_node_id":"W1","origin_zone_id":"asia","origin_scope":"global"}]`
	if err := json.Unmarshal([]byte(in), &b); err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(map[string]any{"broadcasts": b})
	for _, want := range []string{`"origin_node_id":"W1"`, `"origin_zone_id":"asia"`, `"origin_scope":"global"`} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("%s missing from %s", want, out)
		}
	}
}
