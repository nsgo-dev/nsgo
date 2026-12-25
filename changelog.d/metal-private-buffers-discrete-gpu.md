### Fixed

- Keep Metal buffers in GPU memory on discrete GPUs, so compute kernels stop reading storage buffers over PCIe. (#5675 by @houko)
