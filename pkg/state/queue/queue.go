// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package queue provides a small priority queue for items that know how to
// order themselves. It replaces the priority queue from
// github.com/golang-collections/go-datastructures, keeping the same ordering
// rules, but Get never blocks: it returns ErrEmpty if the queue is empty.
package queue

import (
	"errors"
	"sort"
	"sync"
)

// ErrEmpty is returned by Get when the queue has no items.
var ErrEmpty = errors.New("queue is empty")

// Item is an element of a PriorityQueue.
type Item interface {
	// Compare returns 1 if this item is greater than other, 0 if they are
	// equal, and -1 if this item is less than other. Lower items come out of
	// the queue first.
	Compare(other Item) int
}

// PriorityQueue keeps items sorted in ascending order. Items that compare as
// equal to an item already in the queue are dropped. It is safe for
// concurrent use.
type PriorityQueue struct {
	mu    sync.Mutex
	items []Item
}

// NewPriorityQueue returns an empty queue with room for hint items.
func NewPriorityQueue(hint int) *PriorityQueue {
	return &PriorityQueue{items: make([]Item, 0, hint)}
}

// Put adds items to the queue in sorted order.
func (pq *PriorityQueue) Put(items ...Item) error {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	for _, item := range items {
		pq.insert(item)
	}
	return nil
}

func (pq *PriorityQueue) insert(item Item) {
	equalFound := false
	i := sort.Search(len(pq.items), func(i int) bool {
		result := pq.items[i].Compare(item)
		if result == 0 {
			equalFound = true
		}
		return result >= 0
	})
	if equalFound {
		return
	}
	pq.items = append(pq.items, nil)
	copy(pq.items[i+1:], pq.items[i:])
	pq.items[i] = item
}

// Get removes and returns up to number items from the front of the queue.
// It returns ErrEmpty if the queue has no items.
func (pq *PriorityQueue) Get(number int) ([]Item, error) {
	if number < 1 {
		return nil, nil
	}
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if len(pq.items) == 0 {
		return nil, ErrEmpty
	}
	if number > len(pq.items) {
		number = len(pq.items)
	}
	out := make([]Item, number)
	copy(out, pq.items[:number])
	clear(pq.items[:number])
	pq.items = pq.items[number:]
	return out, nil
}

// Peek returns the item at the front of the queue without removing it, or nil
// if the queue is empty.
func (pq *PriorityQueue) Peek() Item {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if len(pq.items) == 0 {
		return nil
	}
	return pq.items[0]
}

// Empty reports whether the queue has no items.
func (pq *PriorityQueue) Empty() bool {
	return pq.Len() == 0
}

// Len returns the number of items in the queue.
func (pq *PriorityQueue) Len() int {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	return len(pq.items)
}
