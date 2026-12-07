package agent

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/heainframework/heain-sdk/core"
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
