package cable

import (
	"errors"
	"testing"
)

func TestVoltForge02(t *testing.T) {
	if got := ClassifyCertificateAdmission(false); got != "retest_required" {
		t.Fatalf("got %s", got)
	}
	if !errors.Is(LoadCertificateAdmission(false), ErrCertificateAdmissionMissing) {
		t.Fatal("missing identity was not preserved")
	}
}
