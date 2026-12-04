package ruleix

func (e *vectorEditor[T]) Truncate(length uint64) {
	e.requireOpen()
	if length > e.view.length {
		panic("ruleix: persistent vector truncate exceeds length")
	}
	if length == e.view.length {
		return
	}
	if e.view.isFlat() {
		e.truncateFlat(length)
		return
	}
	if length == 0 {
		e.view = persistentVector[T]{}
		return
	}
	pageCount := (length + vectorPageSize - 1) >> vectorPageBits
	e.view.root = e.pruneNode(e.view.root, e.view.height, pageCount)
	if used := int(length & (vectorPageSize - 1)); used != 0 && e.view.page(uint32(pageCount-1)) != nil {
		page := e.editPage(uint32(pageCount - 1))
		if len(page.items) > used {
			clear(page.items[used:])
			page.items = page.items[:used]
		}
	}
	e.view.length = length
	for e.view.height > 0 && e.view.root != nil && len(e.view.root.children) == 1 {
		e.view.root = e.view.root.children[0]
		e.view.height -= vectorBranchBits
	}
	if e.view.root == nil {
		e.view.height = 0
	}
}

func (e *vectorEditor[T]) pruneNode(node *vectorNode[T], shift uint8, pages uint64) *vectorNode[T] {
	if node == nil || pages >= uint64(1)<<(shift+vectorBranchBits) {
		return node
	}
	node = e.editNode(node)
	if shift == 0 {
		if int(pages) < len(node.pages) {
			clear(node.pages[pages:])
			node.pages = node.pages[:pages]
		}
		return node
	}
	width := uint64(1) << shift
	count := (pages + width - 1) / width
	if int(count) < len(node.children) {
		clear(node.children[count:])
		node.children = node.children[:count]
	}
	if count > 0 && int(count) <= len(node.children) {
		node.children[count-1] = e.pruneNode(node.children[count-1], shift-vectorBranchBits, pages-(count-1)*width)
	}
	return node
}
