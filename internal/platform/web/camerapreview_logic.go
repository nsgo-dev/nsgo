package web

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webCameraObjectFit maps core.CameraPreview's "resizeMode" prop to CSS object-fit.
func webCameraObjectFit(mode any) string {
	switch mode {
	case "contain":
		return "contain"
	case "stretch":
		return "fill"
	default:
		return "cover"
	}
}

// webCameraPreviewError maps a browser getUserMedia DOMException name and
// message to driver.CameraPreviewError matching macOS's error reasons.
func webCameraPreviewError(name, message, device string) driver.CameraPreviewError {
	switch name {
	case "NotAllowedError", "PermissionDeniedError", "SecurityError":
		if message == "" {
			message = "camera access denied"
		}
		return driver.CameraPreviewError{Reason: "denied", Message: message}
	case "NotFoundError", "DevicesNotFoundError", "OverconstrainedError":
		if message == "" {
			if device != "" {
				message = fmt.Sprintf("the camera %q is not connected", device)
			} else {
				message = "no camera is connected"
			}
		}
		return driver.CameraPreviewError{Reason: "not-found", Message: message}
	default:
		if message == "" {
			message = "the camera cannot be used"
		}
		return driver.CameraPreviewError{Reason: "failed", Message: message}
	}
}
