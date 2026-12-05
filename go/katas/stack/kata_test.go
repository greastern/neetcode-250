package stack

import (
	"testing"
)

// Flip to true when you start this kata. Every test below is skipped until you do.
const begun = false

func start(t *testing.T) {
	t.Helper()
	if !begun {
		t.Skip("kata not started: set begun = true at the top of kata_test.go")
	}
}

func TestStack(t *testing.T) {
	start(t)
	var s Stack[string]
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop on empty stack should return ok=false")
	}
	s.Push("a")
	s.Push("b")
	if v, ok := s.Peek(); !ok || v != "b" {
		t.Fatalf("Peek = %q,%v want b,true", v, ok)
	}
	if s.Len() != 2 {
		t.Fatalf("Len = %d want 2", s.Len())
	}
	if v, _ := s.Pop(); v != "b" {
		t.Fatalf("Pop = %q want b", v)
	}
	if v, _ := s.Pop(); v != "a" {
		t.Fatalf("Pop = %q want a", v)
	}
	if s.Len() != 0 {
		t.Fatal("stack should be empty")
	}
}

func TestQueue(t *testing.T) {
	start(t)
	var q Queue[int]
	for i := 1; i <= 3; i++ {
		q.Enqueue(i)
	}
	for want := 1; want <= 3; want++ {
		if v, ok := q.Dequeue(); !ok || v != want {
			t.Fatalf("Dequeue = %d,%v want %d,true", v, ok, want)
		}
	}
	if _, ok := q.Dequeue(); ok || q.Len() != 0 {
		t.Fatal("queue should be empty")
	}
}
