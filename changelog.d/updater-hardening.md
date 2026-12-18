### Security

- Ask the origin for the release manifest when a mirror served one, and take the origin's when it lists a newer build. (#4901 by @houko)
- Record only the releases an installation takes as accepted, so another channel's manifest cannot block updates. (#4901 by @houko)
- Refuse a release manifest that names another app, and have nsgo build and nsgo sign updates name the app. (#4901 by @houko)
- Stop an update download at the package's signed size, and leave a source that sends too little to keep going. (#4901 by @houko)
- Take the macOS update helper's request only from the app, and verify the staged bundle again before swapping it in. (#4901 by @houko)
