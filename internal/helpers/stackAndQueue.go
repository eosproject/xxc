package helpers

import "errors"

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(data T) {
	s.items = append(s.items, data)
}

func (s *Stack[T]) Pop() (T, bool) {
	var t T
	if len(s.items) > 0 {
		t = s.items[len(s.items)-1]
		s.items = s.items[:len(s.items)-1]
		return t, true
	}
	return t, false
}

func (s *Stack[T]) Leading() *T {
	if len(s.items) > 0 {
		return &s.items[len(s.items)-1]
	}
	return nil
}

func (s *Stack[T]) MustPop() T {
	var t T
	if len(s.items) == 0 {
		panic(errors.New("stack is empty"))
	}
	t = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return t
}

func (s *Stack[T]) Empty() bool {
	return len(s.items) == 0
}

type Queue[T any] struct {
	items []T
}

func (s *Queue[T]) Push(data T) {
	s.items = append(s.items, data)
}

func (s *Queue[T]) Pop() (T, bool) {
	var t T
	if len(s.items) > 0 {
		t = s.items[0]
		s.items = s.items[1:]
		return t, true
	}
	return t, false
}

func (s *Queue[T]) MustPop() T {
	var t T
	if len(s.items) == 0 {
		panic(errors.New("queue is empty"))
	}
	t = s.items[0]
	s.items = s.items[1:]
	return t
}

func (s *Queue[T]) Leading() *T {
	if len(s.items) > 0 {
		return &s.items[0]
	}
	return nil
}

func (s *Queue[T]) Empty() bool {
	return len(s.items) == 0
}
