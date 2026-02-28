All 12 plan files are in place. Here's the summary and recommended execution order:

## Plan Files Summary

| File | Title | Priority | Depends On | What It Covers |
|------|-------|----------|------------|----------------|
| `01` | Audio Format Handling + Race Protection | HIGH | - | Multi-format sample conversion, `atomic.Bool` for `running`, mutex for `onData` |
| `02` | Fix Network Output Protocols | HIGH | - | UDP binary frame rate fix, UDP JSON actually sends JSON, OSC binary protocol |
| `03` | Frame Rate Config + Dedup | HIGH | - | `FrameRate` field in `DecoderConfig`, `-fps` CLI flag, dedup `closestFrameRate` |
| `04` | Dead Code Marking | HIGH | 03 | Mark unused files/types with comments, remove `ErrNoSync`, remove `internal/network/` |
| `05` | SignalLevel Type Migration | HIGH | - | Move `SignalLevel` enum to `ltc` package, change `Timecode.DBFS` to `float32` |
| `06` | Doc Comments | MEDIUM | 04, 05 | Add godoc comments to ~10 undocumented exported identifiers |
| `07` | TerminalOutput io.Writer | MEDIUM | 05 | Accept `io.Writer`, replace `fmt.Printf` with `fmt.Fprintf`, add tests |
| `08` | Parity Validation | MEDIUM | - | Integrate `ParityValidator` into decoder, fix `checkEnabled`, drop counter |
| `09` | Hot Path Allocations | MEDIUM | - | Pre-allocate slices, `strings.Repeat` for `LevelBar` |
| `10` | CLI Flags | MEDIUM | 02, 07 | `-samplerate`, `-json`, `-udp`, `-osc-host`, `-osc-port` flags |
| `11` | Output Test Coverage | MEDIUM | 02, 07 | Tests for UDP, OSC, Terminal outputs with local UDP listeners |
| `12` | Repo Hygiene | MEDIUM | - | Fix `go.mod` version, remove binaries, `.gitignore`, fix test names |

## Recommended Execution Order

Plans can be run in this order with minimal merge conflicts:

1. **12** (repo hygiene - quick wins, no code deps)
2. **01** (audio format - self-contained)
3. **09** (hot path allocations - small, no deps)
4. **08** (parity validation - self-contained)
5. **05** (SignalLevel migration - affects many files, do before 06/07)
6. **02** (network output fixes - self-contained)
7. **03** (frame rate config - self-contained)
8. **04** (dead code - after 03 for closestFrameRate)
9. **06** (doc comments - after 04 and 05 so identifiers are stable)
10. **07** (terminal refactor - after 05 for SignalLevel)
11. **10** (CLI flags - after 02 and 07)
12. **11** (output tests - after 02 and 07)

Each plan is self-contained enough that an agent can execute it independently with the noted dependency order.

---

