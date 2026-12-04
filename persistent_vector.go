package ruleix

const (
	vectorPageBits   = 8
	vectorPageSize   = 1 << vectorPageBits
	vectorBranchBits = 6
	vectorBranchSize = 1 << vectorBranchBits
)

// A frozen vector has no mutable editor or backward version link. Missing pages
// represent zero values, so sparse uint32 slots do not require a dense prefix.
type persistentVector[T any] struct {
	root   *vectorNode[T]
	length uint64
	height uint8
}

type vectorEditToken struct{ marker byte }

type vectorNode[T any] struct {
	owner    *vectorEditToken
	children []*vectorNode[T]
	pages    []vectorPage[T]
}

type vectorPage[T any] struct {
	owner *vectorEditToken
	items []T
}

func (v persistentVector[T]) Len() uint64 { return v.length }

func (v persistentVector[T]) Get(index uint32) T {
	if uint64(index) >= v.length {
		panic("ruleix: persistent vector index out of range")
	}
	if v.isFlat() {
		return v.flatValues()[index]
	}
	page := v.page(index >> vectorPageBits)
	if page == nil || int(index&(vectorPageSize-1)) >= len(page.items) {
		var zero T
		return zero
	}
	return page.items[index&(vectorPageSize-1)]
}

func (v persistentVector[T]) page(number uint32) *vectorPage[T] {
	if v.isFlat() {
		if number == 0 {
			return &v.root.pages[0]
		}
		return nil
	}
	node := v.root
	for shift := v.height; shift > 0 && node != nil; shift -= vectorBranchBits {
		child := (number >> shift) & (vectorBranchSize - 1)
		if int(child) >= len(node.children) {
			return nil
		}
		node = node.children[child]
	}
	if node == nil || int(number&(vectorBranchSize-1)) >= len(node.pages) {
		return nil
	}
	page := &node.pages[number&(vectorBranchSize-1)]
	if page.owner == nil {
		return nil
	}
	return page
}

func (v persistentVector[T]) Edit() *vectorEditor[T] {
	return &vectorEditor[T]{view: v, token: &vectorEditToken{}}
}

type vectorEditor[T any] struct {
	view   persistentVector[T]
	token  *vectorEditToken
	closed bool
}

func (e *vectorEditor[T]) requireOpen() {
	if e.closed {
		panic("ruleix: closed persistent vector editor")
	}
}

func (e *vectorEditor[T]) Freeze() persistentVector[T] {
	e.requireOpen()
	view := e.view
	e.view, e.token, e.closed = persistentVector[T]{}, nil, true
	return view
}

func (e *vectorEditor[T]) Set(index uint32, value T) {
	e.requireOpen()
	if e.view.isFlat() {
		e.setFlat(index, value)
		return
	}
	page := e.editPage(index >> vectorPageBits)
	offset := int(index & (vectorPageSize - 1))
	page.items = growVectorSlice(page.items, offset+1, vectorPageSize)
	page.items[offset] = value
	e.view.length = max(e.view.length, uint64(index)+1)
}

func (e *vectorEditor[T]) editNode(node *vectorNode[T]) *vectorNode[T] {
	if node == nil {
		return &vectorNode[T]{owner: e.token}
	}
	if node.owner == e.token {
		return node
	}
	return &vectorNode[T]{owner: e.token,
		children: append([]*vectorNode[T](nil), node.children...),
		pages:    append([]vectorPage[T](nil), node.pages...)}
}

func (e *vectorEditor[T]) editPage(number uint32) *vectorPage[T] {
	for number>>(e.view.height+vectorBranchBits) != 0 {
		if e.view.root != nil {
			e.view.root = &vectorNode[T]{owner: e.token, children: []*vectorNode[T]{e.view.root}}
		}
		e.view.height += vectorBranchBits
	}
	e.view.root = e.editNode(e.view.root)
	node := e.view.root
	for shift := e.view.height; shift > 0; shift -= vectorBranchBits {
		child := int((number >> shift) & (vectorBranchSize - 1))
		node.children = growVectorSlice(node.children, child+1, vectorBranchSize)
		node.children[child] = e.editNode(node.children[child])
		node = node.children[child]
	}
	position := int(number & (vectorBranchSize - 1))
	node.pages = growVectorSlice(node.pages, position+1, vectorBranchSize)
	page := &node.pages[position]
	if page.owner != e.token {
		*page = vectorPage[T]{owner: e.token, items: append([]T(nil), page.items...)}
	}
	return page
}

func growVectorSlice[T any](items []T, size, maximum int) []T {
	if size <= len(items) {
		return items
	}
	if size <= cap(items) {
		return items[:size]
	}
	capacity := max(4, cap(items)*2, size)
	capacity = min(capacity, maximum)
	next := make([]T, size, capacity)
	copy(next, items)
	return next
}
