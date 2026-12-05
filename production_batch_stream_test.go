package ruleix_test

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

// A fresh request walks observed store/slot combinations for one fixture buyer.
// Neighbors differ in 1–3 of store, weekday, type and time; no missing keys or
// timestamp nonces are invented to make requests unique. This is a deterministic
// stress distribution over observed combinations, not measured traffic frequency.
type productionRequestGraph struct {
	offers []productionDumpConstraint
	edges  [][]int
}

type productionRequestStream struct {
	graphs   []productionRequestGraph
	random   *rand.Rand
	seen     map[[32]byte]struct{}
	repeated [][]productionDumpConstraint
	turn     int
}

func newProductionRequestStream(t testing.TB, bank [][]productionDumpConstraint, fresh bool) *productionRequestStream {
	t.Helper()
	require.NotEmpty(t, bank)
	stream := &productionRequestStream{random: rand.New(rand.NewPCG(0x72756c656978, 0x6261746368))}
	if !fresh {
		stream.repeated = bank
		return stream
	}
	stream.seen = make(map[[32]byte]struct{})
	for _, request := range bank {
		require.NotEmpty(t, request)
		graph := productionRequestGraph{offers: request, edges: make([][]int, len(request))}
		for i, from := range request {
			require.Equal(t, request[0].CustomerUUID, from.CustomerUUID)
			require.Equal(t, request[0].Activity, from.Activity)
			for j, to := range request {
				changes := productionDumpSlotFor(from).changes(productionDumpSlotFor(to))
				if changes >= 1 && changes <= 3 {
					graph.edges[i] = append(graph.edges[i], j)
				}
			}
			require.NotEmpty(t, graph.edges[i], "request has no observed neighbor for offer %d", i)
		}
		stream.graphs = append(stream.graphs, graph)
	}
	return stream
}

// fill runs only while the benchmark timer is stopped. Fingerprints reject
// complete-batch repeats across the whole run, rather than only within a chunk.
// Seen fingerprints are generator memory, not search allocation measurements.
func (s *productionRequestStream) fill(t testing.TB, dst []productionDumpConstraint) {
	t.Helper()
	if len(s.repeated) != 0 {
		copy(dst, s.repeated[s.turn%len(s.repeated)])
		s.turn++
		return
	}
	// Uniqueness applies to the actual batch submitted to Search. Fresh benchmarks
	// use 100 offers; finite short-prefix domains use the Repeated control.
	for range 10000 {
		graph := &s.graphs[s.random.IntN(len(s.graphs))]
		position := s.random.IntN(len(graph.offers))
		for i := range dst {
			dst[i] = graph.offers[position]
			choices := graph.edges[position]
			position = choices[s.random.IntN(len(choices))]
		}
		key := productionRequestFingerprint(dst)
		if _, duplicate := s.seen[key]; !duplicate {
			s.seen[key] = struct{}{}
			return
		}
	}
	t.Fatal("observed workload cannot supply another unique request; use Repeated for this prefix")
}

func productionRequestFingerprint(request []productionDumpConstraint) [32]byte {
	hash := sha256.New()
	var number [8]byte
	for _, query := range request {
		hash.Write(query.CustomerUUID[:])
		hash.Write(query.StoreUUID[:])
		for _, value := range []string{query.SlotDay, query.SlotType} {
			binary.LittleEndian.PutUint64(number[:], uint64(len(value)))
			hash.Write(number[:])
			hash.Write([]byte(value))
		}
		for _, instant := range [...]int64{
			query.Activity.since.UnixNano(), query.Activity.until.UnixNano(),
			query.SlotTime.since.UnixNano(), query.SlotTime.until.UnixNano(),
		} {
			binary.LittleEndian.PutUint64(number[:], uint64(instant))
			hash.Write(number[:])
		}
	}
	var result [32]byte
	copy(result[:], hash.Sum(nil))
	return result
}
