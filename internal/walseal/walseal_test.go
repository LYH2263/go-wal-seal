package walseal_test
import ("testing"; "github.com/LYH2263/go-wal-seal/internal/walseal")
func TestSealUniqueNames(t *testing.T) {
	dir := t.TempDir()
	p1, _ := walseal.Seal(dir, []byte("a"))
	p2, _ := walseal.Seal(dir, []byte("b"))
	if p1 == p2 { t.Fatal("same path") }
	ls, _ := walseal.List(dir)
	if len(ls) != 2 { t.Fatalf("count=%d", len(ls)) }
}
