exec
========

Package exec wraps `os/exec` with command string parsing and channel I/O.
`Command` accepts single and double quotes, including empty quoted arguments
and quoted fragments within an argument.

This package is experimental. Use `Command` or a keyed `Cmd` literal with the
embedded `Cmd` field.

## Channel I/O

- Open channels before starting the command. Use the wrapper's `Run` or
  `Start` and `Wait` methods to manage their lifetime.
- Close the channel from `StdinChannel` after sending the final input to
  deliver EOF. Use `StdinChannelWithDone` if the command can exit or stop
  reading before the final input. Select on the done signal alongside sends
  to let the producer stop when the input bridge closes.
- Read `StdoutChannel` and `StderrChannel` until they close. Each channel
  preserves line endings and includes a final partial line. You can consume
  output while the command runs or after it finishes. Pending output is buffered
  in memory.

This package is imported by [crun of go edition](https://github.com/shenwei356/crun/blob/master/go/crun.go)
