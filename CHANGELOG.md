# Changelog — xb-voice

## v0.2.3 — 2026-12-15

- Filter out the caller's own hosted session during `titleSearch` matchmaking queries so a host does not match itself.
- Store reported `XONLINE_NAT_*` metadata on sessions and enforce peer-to-peer NAT compatibility (`strict x strict` and `strict x moderate` refused across distinct networks, with a same-LAN exception and fail-open behavior when NAT is unknown).

## v0.2.2 — 2026-12-14

- Handle termination during service restarts. Allow active requests up to six seconds to finish. Long-lived connections can close at the deadline.

## v0.2.0 — 2026-11-02

- Title matchmaking on service 6: every title other than the dashboard gets its own
  session pool keyed by title id (no leakage across titles). Host create/update with
  stored attributes and counts, `xmatchclient.srf` attribute search (tag/type/value
  equality, null = wildcard, `num_users` against public open slots, newest first, at
  most 10), find-by-id and delete scoped to the title, and host-refresh expiry
  (`XB_VOICE_TITLE_TTL`, default 15 min).
- The dashboard voice-chat path is unchanged.
- Honest status: unit-tested only (`-race`); no title has been verified against it.
  Search semantics and the TTL are inferred (Xombie leaves matching as a TODO).

## v0.1.2 — 2026-10-18

- Fix: generated session ids carry key type bits `0x80` (online peer) in the first byte.
  The dashboard registers the id with XNetRegisterKey, which accepts only the types
  `0x00`, `0x80` and `0xE0` (`id[0] & 0xE0`) and answers 0x2726 for any other, so about
  six of eight random ids ended in the Xbox Live error. Bytes 1..7 are also never all
  zero, so a generated id can never read as a create.

## v0.1.1 — 2026-10-18

- Fix: the dashboard's create request carries `flags<<4` in the session-id slot, not
  zeros. A flagged id that is not a known session is now a create (it answered 404 and
  the console showed an Xbox Live error); a known id is still an update, and generated
  ids never take that shape.

## v0.1.0 — 2026-10-17

- First release: native service 6 (xmatch) for the dashboard's voice chat sessions
  (create/update, find by id, delete), mirrored into the neutral voice service,
  authorization through it. No media; other titles and other searches answer 501.
