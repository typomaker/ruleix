package ruleix

// A read view shares immutable arrays and payloads, with no build-time state.
// Publication marks the native header array shared so fitting cannot recycle it
// while a previous Search still retains the view.
func (i *orderedIndex[V]) readonly() orderedIndex[V] {
	i.headersShared = true
	return orderedIndex[V]{
		compare: i.compare, blocks: i.blocks, blockPrefix: i.blockPrefix,
		rangeBlocks: i.rangeBlocks, routing: i.routing, singletons: i.singletons,
		metadataPrepared: i.metadataPrepared, rangesPrepared: i.rangesPrepared,
		bitmapsPrepared: i.bitmapsPrepared, headersShared: true,
	}
}
