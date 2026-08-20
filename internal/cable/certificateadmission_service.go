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
	return fmt.Errorf("load certificateadmission: %v", ErrCertificateAdmissionMissing)
}
