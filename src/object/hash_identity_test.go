package object

import "testing"

func TestStringIdentityEvenAtEqualDigest(t *testing.T) {
	a := (&String{Value: "alpha"}).HashKey()
	b := (&String{Value: "beta"}).HashKey()
	if a.Text != "alpha" || b.Text != "beta" {
		t.Fatal("exact text missing from identity")
	}
	// Deliberately force equal digests at the key-representation boundary.
	// This is not a claim that these two strings collide under FNV.
	b.Value = a.Value
	h := map[HashKey]int{a: 1, b: 2}
	if len(h) != 2 || h[a] != 1 || h[b] != 2 {
		t.Fatal("digest collision lost exact key")
	}
}
