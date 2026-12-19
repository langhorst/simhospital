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

package queue

import (
	"errors"
	"testing"
)

// item orders by key; items with the same key keep insertion order, like
// the Event and HL7Message types in pkg/state.
type item struct {
	key  int
	name string
}

func (i item) Compare(other Item) int {
	if i.key > other.(item).key {
		return 1
	}
	return -1
}

// exact orders by key and reports equal keys as equal, so duplicates are dropped.
type exact int

func (e exact) Compare(other Item) int {
	o := other.(exact)
	switch {
	case e > o:
		return 1
	case e < o:
		return -1
	}
	return 0
}

func TestOrderAndInsertionOrderForTies(t *testing.T) {
	pq := NewPriorityQueue(4)
	pq.Put(item{3, "c"}, item{1, "a1"}, item{2, "b"}, item{1, "a2"})

	if got := pq.Peek().(item).name; got != "a1" {
		t.Errorf("Peek() = %q, want %q", got, "a1")
	}
	var got []string
	for !pq.Empty() {
		items, err := pq.Get(1)
		if err != nil {
			t.Fatalf("Get(1) failed with %v", err)
		}
		got = append(got, items[0].(item).name)
	}
	want := []string{"a1", "a2", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestEqualItemsAreDropped(t *testing.T) {
	pq := NewPriorityQueue(0)
	pq.Put(exact(1), exact(2), exact(1))
	if got := pq.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

func TestEmpty(t *testing.T) {
	pq := NewPriorityQueue(0)
	if pq.Peek() != nil {
		t.Error("Peek() on empty queue is not nil")
	}
	if _, err := pq.Get(1); !errors.Is(err, ErrEmpty) {
		t.Errorf("Get(1) on empty queue got error %v, want %v", err, ErrEmpty)
	}
	pq.Put(exact(1), exact(2))
	if items, err := pq.Get(5); err != nil || len(items) != 2 {
		t.Errorf("Get(5) = %v, %v; want 2 items, nil", items, err)
	}
}
