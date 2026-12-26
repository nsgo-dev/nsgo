### Changed

- `nsgo i18n` writes one text per line, so branches that add messages at different places of a catalog merge without conflicts in `catalog_gen.go`. Run it once in each `locales` directory to move to the new form. (#6264)
