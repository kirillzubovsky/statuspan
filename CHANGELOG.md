# Changelog

### v0.3.0

CLI binaries only. This release does not include StatusPan.dmg. That disk image will return in a later release.

- Agent hooks: `statuspan hooks install <claude|grok|codex|cursor|gemini>` reports sessions automatically. A prompt is the title, tool calls are notes, permission prompts are blocked, and turn or session end is done. Secret redaction is best-effort. Hooks only post status.
- Smart job titles on the local board (⋯ menu, off by default, optional on-device model).
- Local posts show provenance (`via local`). Relay writes already stamp the token, IP, and country.

### v0.2.0

- Embedded agent instructions: `statuspan agent` and `statuspan run`.
- Marketing site adds SEO, llms.txt, OpenAPI, and an agent skill.

### v0.1.1

- macOS release binaries are signed and notarized. The tag workflow skips an unsigned upload when that GitHub release already exists.
- statuspan.com and www.statuspan.com serve the marketing site.

### v0.1.0

- Local loopback board, optional Cloudflare relay, marketing site, and CLI installer.
