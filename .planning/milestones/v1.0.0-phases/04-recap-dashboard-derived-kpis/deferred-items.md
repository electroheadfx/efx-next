# Deferred Items — Phase 04 (recap-dashboard-derived-kpis)

Out-of-scope discoveries logged during execution. Not fixed here.

## Found during 04-01

- **`gsd.Totals.CompletePhases` reaches the recap frame but not the JSON envelope.** 04-01 added the derived complete-phase count to `internal/gsd/model.go` (`RecomputeTotals` accumulates it) and `internal/tui/recap.go`'s progress line reads it, but `internal/render/recap.go`'s `jsonRecapTotals` publishes only `phases`, `plans`, `summaries`, `problems`, the three severity counters and `flags`. `recap --json` therefore cannot show the same "phases N/M" figure the screen shows, which is the drift T-04-03's mitigation ("the recap rendering the same fixture the envelope test uses") exists to catch. The envelope's totals shape is 04-03's file (KPI-01, "progress derived from artifacts with one documented precedence rule"), so the field is left to that plan rather than added here.

- **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go:566`) is flaky under full-suite load.** Observed once during 04-01's `go test ./... -count=1` wave gate ("no output line within 3s", 3.16s) and green in the very next full run (66.6s) and in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 1.2s). Pre-existing phase-01 code, already recorded in `03-deferred-items.md` when 03-03 hit it; unrelated to every file 04-01 touched. Not fixed (scope boundary). Possible fix later: widen the 3-second output window or poll instead of sleeping.

- **`TestWatchDirReCoversRemovedNamespaceDirectory` (`internal/watch`) failed once under full-suite load** ("covered" assertion) and passed standalone and on the package's re-run; the full suite has been green over it since. Watcher-recovery timing, pre-existing phase-02 code, no relationship to 04-01's files. Not fixed (scope boundary).
  status: acknowledged
