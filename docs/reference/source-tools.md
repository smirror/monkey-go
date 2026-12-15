# Source tools

## Formatting

```sh
./monkey fmt program.mk
./monkey fmt --diff a.mk b.mk
./monkey fmt --check src/engine/stdlib/*.mk
./monkey fmt --write a.mk b.mk
```

With one file and no mode, `fmt` prints the formatted source. Select one
mode before the paths to check or change several files. Use `--` before
a filename beginning with a dash.

| Mode | Effect | Exit status on a change |
| --- | --- | --- |
| `--check` | Print each path that needs formatting | 1 |
| `--diff` | Print a unified diff with zero lines of context | 1 |
| `--write` | Replace each changed file | 0 |

Formatting parses the source without expanding macros, checking types,
resolving imports or running code. It normalizes spaces and indents by
four spaces per enclosing line of open delimiters. It keeps line breaks
(including CRLF and the presence or absence of a final newline), comments,
literal spelling and the text around interpolation fields. Expressions in
the fields are formatted. Line breaks can affect how Monkey parses a
record literal or a `break` statement. The formatter checks the token text
and line numbers again before returning the result.

All inputs are parsed before any file is changed. Invalid syntax or usage
exits with 2. I/O errors exit with 1. Only `--write` modifies files. It
accepts writable regular files, rejects symlinks and skips unchanged
files. It checks for changes before replacing a file by rename in its
directory, preserving permission bits. The replacement has a new file
identity. Other hard links still point to the old file and additional
metadata such as extended attributes is not copied. Avoid concurrent edits.
An I/O failure on a later rename does not undo earlier replacements.
