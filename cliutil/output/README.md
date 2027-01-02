# output

`github.com/shenwei356/util/cliutil/output` stages regular files in their
destination directory. Until `Commit` succeeds, an existing file keeps its
contents and a new file stays absent.

## Write with bufio.Writer

Use these snippets inside a function returning `error`. On an early return,
`Abort` removes pending files. After a successful commit it does nothing.

```go
m := output.New()
defer m.Abort()

name, err := m.Prepare("results/report.csv")
if err != nil {
    return err
}
f, err := os.OpenFile(name, os.O_WRONLY, 0)
if err != nil {
    return err
}
w := bufio.NewWriter(f)
for i := 1; i <= 10; i++ {
    if _, err := fmt.Fprintf(w, "%d,%d\n", i, i*i); err != nil {
        return errors.Join(err, f.Close())
    }
}
if err := errors.Join(w.Flush(), f.Close()); err != nil {
    return err
}
return m.Commit()
```

## Write with xopen

[`github.com/shenwei356/xopen`](https://github.com/shenwei356/xopen) selects
gzip from the `.gz` suffix. Check `Close` to catch errors while flushing
buffers and finishing compression.

```go
m := output.New()
defer m.Abort()

name, err := m.Prepare("results/report.csv.gz")
if err != nil {
    return err
}
w, err := xopen.Wopen(name)
if err != nil {
    return err
}
for i := 1; i <= 10; i++ {
    if _, err := fmt.Fprintf(w, "%d,%d\n", i, i*i); err != nil {
        return errors.Join(err, w.Close())
    }
}
if err := w.Close(); err != nil {
    return err
}
return m.Commit()
```

Both snippets ignore cleanup errors from `Abort`. If you call `os.Exit`,
call `Abort` explicitly first because deferred functions will not run.

## Temporary file names

`Prepare` inserts a random string from `crypto/rand.Text()` before the last
extension and prefixes the name with a dot. Always use the returned path.

| Requested path | Temporary path pattern |
| --- | --- |
| `results/report.csv` | `results/.report-<random>.csv` |
| `results/report.csv.gz` | `results/.report.csv-<random>.gz` |
| `results/report` | `results/.report-<random>` |

For a symlink, the temporary file uses the requested name in the resolved
target's directory. A name consisting only of an extension uses `output` as
its stem. To fit 255 bytes, the package shortens the stem and drops the
extension only if it cannot fit even without the stem. Exclusive creation
prevents overwriting another file on a name collision.

## Batches and independent reports

Use the original destination path as the key for every call.

| Method | Behavior |
| --- | --- |
| `Prepare(path)` | Create missing parent directories and return the path to write. |
| `Reopen(path)` | Verify a pending file and return its path for another batch. Open it with `os.O_APPEND` to append. Unmanaged paths pass through unchanged. |
| `CommitFile(path)` | Publish one completed file. A later abort leaves it in place. |
| `AbortFile(path)` | Discard one pending file. |
| `Commit()` | Publish remaining files in path order. |
| `Abort()` | Discard all remaining temporary files. |

For a live report, call `Prepare`, write and close the report, then call
`CommitFile` for each update. If the next update fails, readers still see the
last completed report.

## Guarantees and limits

- Each regular file is published by a same-directory rename. Atomicity depends
  on the filesystem and operating system. If one rename fails, earlier commits
  stand and the manager discards pending files.
- Existing symbolic links are followed. Replacing a regular file preserves its
  permission bits. Other hard links still refer to the previous file.
- `-`, pipes and devices pass through directly. The caller handles stdout
  and any partial stream output. Flushing a staged file does not publish it.
- Validate input and output aliases before writing. Keep the working directory
  fixed and avoid competing writers. Identity checks and renames are separate
  operations.
- You can prepare and reopen distinct paths concurrently. Wait for writers to
  finish before committing or aborting.
