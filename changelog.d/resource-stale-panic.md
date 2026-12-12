### Fixed

- Drop a superseded `Resource` load's panic like its late value and error, instead of raising it to `Catch` or `Report` over the healthy load that replaced it.
