package fileio

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBinarySizeAndSnapshots(t *testing.T) {
	_, root := testRoot(t)
	access := Access{Root: root, Read: true, Write: true}
	data := bytes.Repeat([]byte{255, 0, 128, 10}, MaxBinaryBytes/4)
	if n, problem := access.WriteBytes("file", data); problem != "" || n != len(data) {
		t.Fatal(n, problem)
	}
	first, problem := access.ReadBytes("file")
	if problem != "" || !bytes.Equal(first, data) {
		t.Fatal(len(first), problem)
	}
	first[0] = 0
	if _, problem = access.WriteBytes("file", append(data, 1)); problem != TooLarge {
		t.Fatal(problem)
	}
	again, problem := access.ReadBytes("file")
	if problem != "" || !bytes.Equal(again, data) {
		t.Fatal(len(again), problem)
	}
}

func TestBinaryReadLimit(t *testing.T) {
	dir, root := testRoot(t)
	access := Access{Root: root, Read: true}
	putFile(t, filepath.Join(dir, "file"), "")
	if err := os.Truncate(filepath.Join(dir, "file"), MaxBinaryBytes+1); err != nil {
		t.Fatal(err)
	}
	if got, problem := access.ReadBytes("file"); got != nil || problem != TooLarge {
		t.Fatal(len(got), problem)
	}
}

func TestBinaryDenied(t *testing.T) {
	_, root := testRoot(t)
	denied := Access{Root: root}
	if _, problem := denied.ReadBytes("../bad"); problem != Denied {
		t.Fatal(problem)
	}
	if _, problem := denied.WriteBytes("new", nil); problem != Denied {
		t.Fatal(problem)
	}
}

func TestBinaryGrants(t *testing.T) {
	dir, root := testRoot(t)
	write := Access{Root: root, Write: true}
	if n, problem := write.WriteBytes("file", nil); n != 0 || problem != "" {
		t.Fatal(n, problem)
	}
	read := Access{Root: root, Read: true}
	if data, problem := read.ReadBytes("file"); problem != "" || len(data) != 0 {
		t.Fatal(data, problem)
	}
	if _, problem := read.WriteBytes("file", []byte{1}); problem != Denied {
		t.Fatal(problem)
	}
	if mode, err := os.Stat(filepath.Join(dir, "file")); err != nil || mode.Size() != 0 {
		t.Fatal(err)
	}
}

func TestBinaryFilePaths(t *testing.T) {
	dir, root := testRoot(t)
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	access := Access{Root: root, Read: true, Write: true}
	for _, tc := range []struct {
		name string
		want Failure
	}{
		{"..", InvalidPath}, {"a/b/../c", InvalidPath}, {"sub", NotRegular}, {"missing/child", NotFound}, {"bad\x00name", InvalidPath},
	} {
		if _, got := access.ReadBytes(tc.name); got != tc.want {
			t.Fatal(tc, got)
		}
		if _, got := access.WriteBytes(tc.name, nil); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}

type shortSource struct{}

func (shortSource) WriteTo(w io.Writer) (int64, error) {
	n, err := w.Write([]byte("ab"))
	return int64(n), errors.Join(err, io.ErrUnexpectedEOF)
}

func TestPartialFileReplacement(t *testing.T) {
	dir, root := testRoot(t)
	putFile(t, filepath.Join(dir, "data"), "old")
	a := Access{Root: root, Read: true, Write: true}
	if n, problem := a.replace(writeRequest[io.WriterTo]{"data", shortSource{}}); n != 0 || problem != IOFailure {
		t.Fatal(n, problem)
	}
	checkFiles(t, a).read("data", "ab", "")
}
