// Command split_build routes one stream into two independent indexes.
package main

import (
	"fmt"

	"github.com/typomaker/ruleix"
)

type offer struct {
	domestic bool
	tier     int
}

func main() {
	rule := ruleix.Include(func(o offer) (int, bool) { return o.tier, true })
	schema := ruleix.New[offer, string](rule)
	domestic, overseas := schema.NewBuilder(), schema.NewBuilder()
	rows := []offer{{true, 1}, {false, 1}, {true, 2}}
	for row, id := range ruleix.Zip(rows, []string{"home", "abroad", "premium"}) {
		b := overseas
		if row.domestic {
			b = domestic
		}
		if err := b.Add(row, id); err != nil {
			panic(err)
		}
	}
	for _, b := range []*ruleix.Builder[offer, string]{domestic, overseas} {
		index, err := b.Build()
		if err != nil {
			panic(err)
		}
		found := make([][]string, 1)
		index.Search([]offer{{tier: 1}}, found)
		fmt.Println(found[0])
	}
}
