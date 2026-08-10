package fastcache

import (
	"testing"
	"time"
)

// BenchmarkBucketSetAtNextGen measures writes at the next gen. When the
// key cannot fit into the last chunk in this bucket, a next gen is created.
//
//	go test -run '^$' -bench '^BenchmarkBucketSetAtNextGen$' -benchtime=5000000x -count=5 -benchmem
func BenchmarkBucketSetAtNextGen(b *testing.B) {
	var shard bucket
	// each chunk is 64 * 1024 bytes, so 1024 * 1024 bytes has 16 chunks
	shard.Init(1024 * 1024)
	defer shard.Reset()

	key := []byte("12345678")
	val := []byte(nil)
	// 4+len(key) because kvLen := uint64(len(kvLenBuf) + len(k) + len(v))
	// in the fastcache implementation.
	// - len(kvLenBuf) == 4,
	// - len(k) == len(Key)
	// - len(v) == len(val) == 0
	kvLen := uint64(4 + len(key))
	// do some warmups
	var h uint64 = 1
	for shard.gen < 3 {
		shard.Set(key, val, h)
		h++
	}

	var tTotal time.Duration
	var tMax time.Duration
	var gens uint64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if nextGen(&shard, kvLen) {
			start := time.Now()
			shard.Set(key, val, h)
			d := time.Since(start)
			tTotal += d
			if d > tMax {
				tMax = d
			}
			gens++
		} else {
			shard.Set(key, val, h)
		}
		h++
	}
	b.StopTimer()

	if gens > 0 {
		b.ReportMetric(float64(tTotal.Nanoseconds())/float64(gens), "gen/ns/avg")
		b.ReportMetric(float64(tMax.Nanoseconds()), "gen/ns/max")
		b.ReportMetric(float64(gens), "gen/count")
	}
}

func nextGen(b *bucket, kvLen uint64) bool {
	idxNew := b.idx + kvLen
	chunkIdx := b.idx / chunkSize
	chunkIdxNew := idxNew / chunkSize
	return chunkIdxNew > chunkIdx && chunkIdxNew >= uint64(len(b.chunks))
}
