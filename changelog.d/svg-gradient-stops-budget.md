### Fixed

- Charge SVG gradient stops against the parser's visits budget and cache them per gradient element, so many shapes referencing one large gradient no longer re-parse its stops per shape past every complexity cap.
