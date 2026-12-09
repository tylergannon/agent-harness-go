# Model selection sprint planning

- The existing sprint skill's effective Claude and Codex selections both came from the user's YAML. A migration needs to preserve those choices in real planning runs.
- Gimbal's shared family catalog and its caller-specific defaults live in different packages. They are distinct migration surfaces.
- The Pi adapter accepts a configurable endpoint today. Its catalog parser requires chat and tools capability fields that a plain OpenAI-style model list can omit. An alternate-router demonstration must exercise the request path as well as config parsing.
