// Package fonts holds the font files that Hale installs.
package fonts

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"

	"github.com/HaleLinux/brand/typeset"
)

// figtree are the checksums of the files as the makers of the font published them.
var figtree = map[string]string{
	"Figtree-Regular.ttf":  "448d74e778cc9774db27bd86cf451bba982b2e4dc348f610390eb6e3439cf6ca",
	"Figtree-Medium.ttf":   "358a4de79ae6c3fd7c6a54fcd778c1101ba376af75b8463e715df6988387bc19",
	"Figtree-SemiBold.ttf": "35fc4508d627f8402a7d5ae91d842d1adb36846eea902c0a849642afecd0ac74",
	"Figtree-Bold.ttf":     "71a35e2bd92a05427e2dc9897bab41f8a865800e148238007735b5934508198a",
	"OFL-Figtree.txt":      "140d37233e7f3ce7313798befa9600893bcceaf41a55fa0fa5ad52f7f657a268",
}

func TestFigtreeIsUnchanged(t *testing.T) {
	for name, want := range figtree {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != want {
			t.Errorf("%s is not the published file", name)
		}
	}
}

// A desktop that writes everything in one font needs its Turkish letters in every weight.
func TestTurkishLetters(t *testing.T) {
	for _, family := range []string{"Figtree", "SchibstedGrotesk"} {
		for _, weight := range []string{"Regular", "Medium", "SemiBold", "Bold"} {
			b, err := os.ReadFile(family + "-" + weight + ".ttf")
			if err != nil {
				t.Fatal(err)
			}
			f, err := typeset.Open(b)
			if err != nil {
				t.Fatalf("%s %s: %v", family, weight, err)
			}
			for _, r := range "ğĞşŞıİöÖüÜçÇâîûÂÎÛ’“”…–·" {
				if !f.Has(r) {
					t.Errorf("%s %s has no %c", family, weight, r)
				}
			}
		}
	}
}
