package offidx_test
import ("testing"; "github.com/LYH2263/go-offset-index/internal/offidx")
func TestLookupIncludesHeader(t *testing.T) {
	ix := offidx.New(100)
	ix.Add(10)
	if ix.Lookup(0) != 118 { t.Fatalf("off=%d", ix.Lookup(0)) }
}
