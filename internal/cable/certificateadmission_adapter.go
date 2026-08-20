package cable

import "errors"

func ClassifyCertificateAdmission(present bool) string {
	err := LoadCertificateAdmission(present)
	if err == nil {
		return "ok"
	}
	if errors.Is(err, ErrCertificateAdmissionMissing) {
		return "retest_required"
	}
	return "internal_error"
}
