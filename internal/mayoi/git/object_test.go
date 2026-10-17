package git

import (
	"errors"
	"testing"
)

func TestBoundedObjectReaderDoesNotDownloadOversizedBlob(t *testing.T) {
	run := func(_ []byte, args ...string) ([]byte, error) {
		if args[0] == "rev-parse" {
			return []byte("resolved-object\n"), nil
		}
		if args[0] == "cat-file" && args[1] == "-s" {
			return []byte("2097153\n"), nil
		}
		t.Fatal("oversized payload was requested", args)
		return nil, errors.New("unexpected payload read")
	}
	data, exists, e := ReadObject(run, "HEAD:file.txt", 2<<20)
	if e == nil || !exists || len(data) != 0 {
		t.Fatal("size protection failed", exists, e)
	}
}

func TestObjectReaderUsesPinnedIDAfterResolvingRevision(t *testing.T) {
	resolved := false
	run := func(_ []byte, args ...string) ([]byte, error) {
		if args[0] == "rev-parse" {
			if resolved {
				t.Fatal("revision resolved twice")
			}
			resolved = true
			return []byte("immutable-id\n"), nil
		}
		if len(args) != 3 || args[2] != "immutable-id" {
			t.Fatal("object read followed moving revision", args)
		}
		if args[1] == "-s" {
			return []byte("4\n"), nil
		}
		return []byte("text"), nil
	}
	data, exists, e := ReadObject(run, "HEAD:file.txt", 2<<20)
	if e != nil || !exists || string(data) != "text" {
		t.Fatal("pinned object read", exists, e)
	}
}
