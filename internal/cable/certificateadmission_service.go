package cable

import (
	"errors"
	"fmt"
)

var ErrCertificateAdmissionMissing = errors.New("certificateadmission evidence missing")

func LoadCertificateAdmission(present bool) error {
	if present {
		return nil
	}
	if !present {
		return fmt.Errorf("load certificateadmission: %w", ErrCertificateAdmissionMissing)
	}
	return nil
}
