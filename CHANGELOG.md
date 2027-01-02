# Changelog

## v0.8.0 (2026-01-02)

- Add `cliutil/output` for staging regular files beside their destinations and publishing them atomically after a successful write.

## v0.7.0 (2026-12-31)

- Add `MultiKeySorter.SortStable()` to sort the row-index permutation with the original row order as the tie-breaker. It can use multiple CPUs for large inputs.

## v0.6.1 (2026-12-31)

- `Quantiler` now accumulates finite sums exactly using integer arithmetic and rounds only when returning `Sum` or `Mean`, eliminating intermediate float64 rounding errors. ([#4](https://github.com/shenwei356/util/issues/4))
- Unify `bytesize.Parse` and `bytesize.ParseByteSize` into a single implementation. `Parse` now returns `uint64` and accepts a broader set of numeric forms including `+42`, `1e3K`, hex floats, and comma-grouped thousands. `ParseByteSize` is deprecated and delegates to `Parse`.

## v0.6.0 (2026-12-31)

- Fix `Quantiler.Max()` returning 0 for an empty quantiler instead of 0 (guarded).
- Fix `exec.Cmd.Output()` and `CombinedOutput()` leaking goroutines when called on a misused `Cmd`.
- `MultiKeySorter` now parses each numeric column once up front and reuses the values during sorting, reducing per-comparison allocation. Numeric keys accept prefixed integers (`0b`, `0o`, `0x`), comma-grouped decimals, hex floats, and signed infinities.
- Fix several edge cases across `byteutil`, `cliutil`, `exec`, `math`, `pathutil`, and `stringutil`, and reduce suffix array memory usage in `struct/sa`.

## v0.5.7 (2026-09-21)

- `MultiKeySorter` and `MultiKeyStringSliceList` support sorting by the number of Unicode code points in a field (`SortType.Length`).

## v0.5.6 (2026-05-11)

- `Quantiler` can be reset and reused via `Reset()` without allocating a new instance.

## v0.5.5 (2025-09-28)

- Fix `MultiKeySorter.Less()` and `MultiKeyStringSliceList.Less()` returning `true` instead of `false` for equal elements, which caused incorrect sort results.

## v0.5.4 (2025-04-25)

- `MultiKeySorter` and `MultiKeyStringSliceList` support sorting by date and time fields (`SortType.Date`).

## v0.5.3 (2024-07-15)

- Improve `MultiKeySorter` performance by reducing allocations in the inner comparison loop.

## v0.5.2 (2023-09-22)

- `MultiKeySorter` treats unparseable numeric fields as NaN and sorts them after `+Inf` in ascending order, rather than panicking or producing inconsistent results.

## v0.5.1 (2022-12-02)

- Fix `Quantiler.Q1()` and `Q3()` returning incorrect values for a single-element dataset.

## v0.5.0 (2021-11-08)

- Add `numbers` package with integer utility functions.
- Remove several unused functions from `stringutil`.

## v0.4.0 (2021-09-22)

- Add `Quantiler.Percentile()` for arbitrary percentile queries.

## v0.3.1 (2021-09-03)

- Add `bytesize.FullUnit` to control whether `ByteSize.String()` emits full unit names such as `KB` or short forms such as `K`.
- Add `stats/quantile` package with `Quantiler` for computing min, max, mean, Q1, median, and Q3 over a stream of float64 values.

## v0.3.0 (2021-03-07)

- Restore string-splitting functions that were removed in v0.2.0.

## v0.2.0 (2021-03-07)

- Initial Go module release.

## v0.1.0 (2021-03-02)

- Migrate to Go modules.
