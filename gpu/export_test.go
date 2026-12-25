package gpu

// TranslateLikeHardware makes the software device d translate its pipelines and use a PipelineCache as a device that runs native sources does, which it otherwise skips since it runs the IR itself (#6027), so tests can cover the cache without a GPU.
func TranslateLikeHardware(d *Device) { d.adapter.API = APIMetal }
