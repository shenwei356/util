bytesize
========

Format byte sizes for display and parse size strings into whole byte counts.

Usage
-----

    fmt.Println(bytesize.ByteSize(1024))     // 1.00 KB
    fmt.Println(bytesize.ByteSize(13146111)) // 12.54 MB

    size, err := bytesize.Parse([]byte("1.5 KB"))
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Printf("%d bytes\n", size) // 1536 bytes

Integer byte counts
-------------------

Use `Parse` to get a `uint64` byte count. It accepts a non-negative
number with an optional case-insensitive binary unit from `B` to `YB`.
For example, `1.5K` and `1.5 KB` both return `1536`. Units use powers of 1024,
so `1 GB` is 1073741824 bytes.

Whitespace around the input and between the number and unit is allowed.
Numeric forms such as `+42` and `1e3K` are also accepted.

`Parse` truncates fractional bytes after applying the unit. It returns an
error for an empty value, a bare unit such as `B`, or a result that exceeds
`uint64`. An explicit zero such as `0B` is valid.

`ParseByteSize` is deprecated and delegates to `Parse`.

Use `ByteSize(size)` to format a parsed count for display. If a caller needs an
`int`, check that the count fits before converting it.
