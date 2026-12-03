### Fixed

- On macOS and iOS the game plays at the display's rate instead of a few frames a second: the world draws at the art's density, and the HUD, screens and touch controls over it stay sharp (#146 by @oneo-me)
- The game starts at once instead of checking that every room and chunk can be crossed on each start, which now runs in the content tests (#146 by @oneo-me)
