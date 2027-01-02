package ios

// cameraPreviewGravity maps core.CameraPreview's "resizeMode" prop to the
// AVLayerVideoGravity constant name for AVCaptureVideoPreviewLayer.
func cameraPreviewGravity(mode any) string {
	switch mode {
	case "contain":
		return "AVLayerVideoGravityResizeAspect"
	case "stretch":
		return "AVLayerVideoGravityResize"
	default:
		return "AVLayerVideoGravityResizeAspectFill"
	}
}

// cameraPreviewVideoOrientation maps a UIInterfaceOrientation value (1..4) to
// the matching AVCaptureVideoOrientation value (1..4), or 0 when unknown.
func cameraPreviewVideoOrientation(interfaceOrientation int) int {
	switch interfaceOrientation {
	case 1, 2, 3, 4:
		return interfaceOrientation
	default:
		return 0
	}
}
