package organized

import (
	"errors"
	"sort"
)

// Item is one kind of thing in stock.
type Item struct {
	Name     string
	Quantity int64
	Tag      string
}

// ErrExists is returned when an item is added twice.
var ErrExists = errors.New("item already exists")

// Inventory is the domain: it knows nothing about command lines.
type Inventory struct {
	items []Item
}

// Seeded returns an inventory with a few items.
func Seeded() *Inventory {
	return &Inventory{items: []Item{
		{"bolt", 120, "hardware"},
		{"nut", 8, "hardware"},
		{"glue", 3, "supplies"},
	}}
}

// Items returns the items in name order.
func (inv *Inventory) Items() []Item {
	out := append([]Item(nil), inv.items...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Add stores an item, or returns ErrExists.
func (inv *Inventory) Add(item Item) error {
	for _, have := range inv.items {
		if have.Name == item.Name {
			return ErrExists
		}
	}
	inv.items = append(inv.items, item)
	return nil
}
