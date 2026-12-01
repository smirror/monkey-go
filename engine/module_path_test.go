package engine

import "testing"

func TestResolveModulePath(t *testing.T) {
	for _, tc := range []struct{ importer, name, want string }{
		{"", "lib.mk", "lib.mk"},
		{"main.mk", "./lib.mk", "lib.mk"},
		{"sub/main.mk", "../lib.mk", "lib.mk"},
		{"sub/main.mk", "child/lib.mk", "sub/child/lib.mk"},
		{"sub/main.mk", "../other/./lib.mk", "other/lib.mk"},
	} {
		got, ok := resolveModulePath(modulePath(tc.importer), tc.name)
		if !ok || string(got) != tc.want {
			t.Fatalf("resolve %q from %q = %q, %v", tc.name, tc.importer, got, ok)
		}
	}
}

func TestRejectModulePath(t *testing.T) {
	for _, tc := range []struct{ importer, name string }{
		{"", ""}, {"", "/lib.mk"}, {"", "../lib.mk"},
		{"sub/main.mk", "../../lib.mk"}, {"", "lib.txt"}, {"", "dir\\lib.mk"},
		{"", "C:/lib.mk"}, {"", "a\x00.mk"}, {"", "\xff/../lib.mk"},
		{"../main.mk", "lib.mk"}, {"", "."},
	} {
		if _, ok := resolveModulePath(modulePath(tc.importer), tc.name); ok {
			t.Fatalf("invalid path accepted: %+v", tc)
		}
	}
}
