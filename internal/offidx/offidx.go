package offidx
const headerSize = 8
type Index struct { base uint64; offs []uint64 }
func New(base uint64) *Index { return &Index{base: base} }
func (ix *Index) Add(rel uint64) { ix.offs = append(ix.offs, rel) }
func (ix Index) Lookup(i int) uint64 { return ix.base + headerSize + ix.offs[i] }
