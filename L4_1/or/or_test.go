package or

import (
	"testing"
	"time"
)

func TestOrZeroChannelsClosed(t *testing.T) {
	ch := Or()
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatalf("expected closed channel for zero inputs")
		}
	case <-time.After(50 * time.Millisecond):
		t.Fatalf("timeout waiting for closed channel")
	}
}

func TestOrSingleChannel(t *testing.T) {
	in := make(chan interface{})
	out := Or(in)
	if out != in {
		t.Fatalf("expected Or to return the same channel for single input")
	}
}

func TestOrReturnsWhenAnyCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})

	out := Or(ch1, ch2, ch3)

	go func() {
		close(ch2)
	}()

	select {
	case _, ok := <-out:
		if ok {
			t.Fatalf("expected out to be closed")
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timeout waiting for out to close")
	}
}

func ExampleOr() {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})

	go func() {
		time.Sleep(10 * time.Millisecond)
		close(ch2)
	}()

	<-Or(ch1, ch2)
	// Output:
}
