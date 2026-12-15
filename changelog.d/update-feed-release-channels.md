### Added

- List the newest releases of several release channels in one signed `nsgo-update.yaml` feed, merged with `nsgo sign feed`, which keeps each channel's newest release or, with `-keep N`, its N newest while still offering only the newest, points packages hosted elsewhere to their URL and signs the result, for one feed of every channel or one per channel on any host; `nsgo publish preflight updates -manifest` checks the release in such a feed (#4719 by @oneo-me).
