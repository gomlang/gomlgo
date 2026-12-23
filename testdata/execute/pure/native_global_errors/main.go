package main

import (
	"context"
	"errors"
	"fmt"
	stream "io"
	"io/fs"
	process "os"
	"path/filepath"
	"strconv"
	"strings"
)

var eof = stream.EOF

func main() {
	println(eof.Error(), eof != nil)
	println(errors.Is(fmt.Errorf("wrapped: %w", eof), stream.EOF))
	println(errors.Is(stream.ErrUnexpectedEOF, eof))
	println(process.ErrNotExist == fs.ErrNotExist, errors.Is(process.ErrNotExist, fs.ErrNotExist))
	println(errors.Is(filepath.SkipDir, fs.SkipDir))
	println(errors.Is(context.Canceled, context.DeadlineExceeded))
	_, err := strconv.Atoi("bad")
	println(errors.Is(err, strconv.ErrSyntax))
	_, err = stream.ReadFull(strings.NewReader(""), make([]byte, 1))
	println(err == stream.EOF, errors.Is(err, stream.EOF))
	entries := map[error]string{eof: "end", process.ErrNotExist: "missing"}
	println(entries[err], entries[fs.ErrNotExist])
}
