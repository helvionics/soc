package hal

// CameraFormat defines the pixel encoding on a camera input or output path.
type CameraFormat uint8

const (
	CameraFormatRAW8 CameraFormat = iota
	CameraFormatRAW10
	CameraFormatRAW12
	CameraFormatRGB565
	CameraFormatRGB888
	CameraFormatYUV422
)

// BayerOrder defines the 2x2 color filter array pattern of a raw Bayer sensor.
type BayerOrder uint8

const (
	BayerBGGR BayerOrder = iota
	BayerGBRG
	BayerGRBG
	BayerRGGB
)

// CSIReceiver handles continuous frame capture from a MIPI CSI-2 camera.
type CSIReceiver interface {
	// SetBuffers registers two or more caller-owned framebuffers for DMA
	// capture. Three buffers enable tear-free capture without frame copies.
	SetBuffers(buffers ...[]byte) error

	// Start enables the CSI receiver and begins continuous DMA capture.
	Start() error

	// Stop halts CSI capture and DMA transfers cleanly.
	Stop() error

	// Capture blocks until a newly completed frame is ready, invalidates CPU
	// caches for that buffer, and returns the frame slice.
	Capture() ([]byte, error)
}
