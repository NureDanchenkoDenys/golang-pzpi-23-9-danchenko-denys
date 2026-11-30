package mysql

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestSeedItemDistribution(t *testing.T) {
	books := make([]seedBook, 6)
	first := rand.New(rand.NewSource(41028))
	repeat := rand.New(rand.NewSource(41028))
	sizes := make(map[int]bool)
	pairs := make(map[[2]int]int)
	for i := 0; i < 120; i++ {
		items := sampleItems(i, books, first)
		if !reflect.DeepEqual(items, sampleItems(i, books, repeat)) {
			t.Fatal("склад замовлення змінився за того самого стану генератора")
		}
		sizes[len(items)] = true
		for j, item := range items {
			if item.quantity < 1 || item.quantity > 3 || item.index < 0 || item.index >= len(books) {
				t.Fatalf("некоректна позиція: %+v", item)
			}
			for _, other := range items[:j] {
				if item.index == other.index {
					t.Fatalf("повтор однієї книги в замовленні %d", i)
				}
				key := [2]int{min(item.index, other.index), max(item.index, other.index)}
				pairs[key]++
			}
		}
	}
	if len(sizes) != 3 || pairs[[2]int{0, 1}] <= pairs[[2]int{2, 3}] || pairs[[2]int{2, 3}] == 0 {
		t.Fatalf("розподіл: %v, пари: %v", sizes, pairs)
	}
}
