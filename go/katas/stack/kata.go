// Kata L0 · Stack
// Goal: generics, pointer receivers, slices as stacks and queues
// Run:  go test ./go/katas/stack/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/stack/ — log the kata as "hint" if you peek.
package stack

// Stack is a LIFO stack. The zero value is ready to use.
type Stack[T any] struct {
	items []T
}

// Push adds v on top.
func (s *Stack[T]) Push(v T) {
	// TODO: implement
}

// Pop removes and returns the top value; ok is false if the stack is empty.
func (s *Stack[T]) Pop() (v T, ok bool) {
	// TODO: implement
	return v, false
}

// Peek returns the top value without removing it.
func (s *Stack[T]) Peek() (v T, ok bool) {
	// TODO: implement
	return v, false
}

// Len returns the number of items.
func (s *Stack[T]) Len() int {
	// TODO: implement
	return 0
}

// Queue is a FIFO queue (you'll need this for BFS). The zero value is ready to use.
type Queue[T any] struct {
	items []T
}

// Enqueue adds v at the back.
func (q *Queue[T]) Enqueue(v T) {
	// TODO: implement
}

// Dequeue removes and returns the front value; ok is false if empty.
func (q *Queue[T]) Dequeue() (v T, ok bool) {
	// TODO: implement
	return v, false
}

// Len returns the number of items.
func (q *Queue[T]) Len() int {
	// TODO: implement
	return 0
}
