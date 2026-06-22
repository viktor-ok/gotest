package generic_test

import (
	"testing"

	"unit/tests/generic"
)

func TestAssertFunctions(t *testing.T) {
	t.Run("asserting on integers", func(t *testing.T) {
		AssertEqual(t, 1, 1)
		AssertNotEqual(t, 1, 2)
	})

	t.Run("asserting on strings", func(t *testing.T) {
		AssertEqual(t, "hello", "hello")
		AssertNotEqual(t, "hello", "grace")
	})
}

func TestStack(t *testing.T) {
	t.Run("integer stack", func(t *testing.T) {
		myStackOfInts := generic.NewStack[int]()

		// check stack is empty
		AssertTrue(t, myStackOfInts.IsEmpty())

		// add data and check it's not empty
		myStackOfInts.Push(123)
		AssertFalse(t, myStackOfInts.IsEmpty())

		// add another data
		myStackOfInts.Push(456)
		// take the last result
		value, _ := myStackOfInts.Pop()
		AssertEqual(t, value, 456)

		// take the last result
		value, _ = myStackOfInts.Pop()
		AssertEqual(t, value, 123)

		// now check it is empty
		AssertTrue(t, myStackOfInts.IsEmpty())
	})

	// TODO: next test of strings
	t.Run("string stack", func(t *testing.T) {
		myStackOfString := generic.NewStack[string]()

		// check stack is empty
		AssertTrue(t, myStackOfString.IsEmpty())

		// add data and check it's not empty
		myStackOfString.Push("hello")
		AssertFalse(t, myStackOfString.IsEmpty())

		// add another data
		myStackOfString.Push("good morning")
		// take the last result
		value, _ := myStackOfString.Pop()
		AssertEqual(t, value, "good morning")

		value, _ = myStackOfString.Pop()
		AssertEqual(t, value, "hello")
		AssertTrue(t, myStackOfString.IsEmpty())
	})
}

// ------------------------------------------------------------ |
// assert helpers

func AssertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func AssertNotEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got == want {
		t.Errorf("didn't want %+v", got)
	}
}

func AssertTrue(t *testing.T, got bool) {
	t.Helper()
	if !got {
		t.Errorf("got %v, want true", got)
	}
}

func AssertFalse(t *testing.T, got bool) {
	t.Helper()
	if got {
		t.Errorf("got %v, want false", got)
	}
}
