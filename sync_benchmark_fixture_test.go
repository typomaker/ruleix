package ruleix_test

import "github.com/typomaker/ruleix"

func buildSyncBenchmarkIndex(
	b *ruleix.Builder[syncBenchmarkValue, int], values []syncBenchmarkValue, ids []int,
) (*ruleix.Index[syncBenchmarkValue, int], error) {
	ix, err := b.Build()
	if err != nil {
		return nil, err
	}
	sets := make([][]syncBenchmarkValue, len(values))
	for i := range sets {
		sets[i] = values[i : i+1]
	}
	if err := ix.Upsert(ids, sets); err != nil {
		return nil, err
	}
	if err := ix.Sync(); err != nil {
		return nil, err
	}
	return ix, nil
}

func refreshSyncBenchmarkIndex(
	_ *ruleix.Builder[syncBenchmarkValue, int], ix *ruleix.Index[syncBenchmarkValue, int],
	values []syncBenchmarkValue, ids []int,
) (*ruleix.Index[syncBenchmarkValue, int], error) {
	sets := make([][]syncBenchmarkValue, 16)
	for i := range sets {
		sets[i] = values[i : i+1]
	}
	if err := ix.Upsert(ids[:16], sets); err != nil {
		return nil, err
	}
	return ix, nil
}
