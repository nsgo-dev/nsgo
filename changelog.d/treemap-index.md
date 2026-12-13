### Fixed

- Keep `Treemap` updates with `Motion.Update` linear in leaves: index spots by id once per pose instead of linearly searching the pose for every spot, layer, and label (#4423 by @saieshshirodkar).
