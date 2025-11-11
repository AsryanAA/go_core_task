package main

import (
	"testing"
	"time"
)

func TestAddDoneWait(t *testing.T) {
	wg := NewSemaphoreWaitGroup()

	if err := wg.Add(2); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		wg.Wait()
	}()

	time.Sleep(10 * time.Millisecond) // небольшая задержка, wg должен еще блокировать
	select {
	case <-done:
		t.Fatal("wait returned too early")
	default:
		// ок
	}

	if err := wg.Done(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(10 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("wait returned too early, осталось 1 task")
	default:
		// ок
	}

	if err := wg.Done(); err != nil {
		t.Fatal(err)
	}

	// теперь Wait должен завершиться
	select {
	case <-done:
		// ok
	case <-time.After(time.Millisecond * 50):
		t.Fatal("wait did not return after all Done")
	}
}

func TestDoneTooMany(t *testing.T) {
	wg := NewSemaphoreWaitGroup()

	if err := wg.Add(1); err != nil {
		t.Fatal(err)
	}

	if err := wg.Done(); err != nil {
		t.Fatal(err)
	}

	if err := wg.Done(); err == nil {
		t.Fatal("expected error on extra Done")
	}
}

func TestAddNegative(t *testing.T) {
	wg := NewSemaphoreWaitGroup()

	if err := wg.Add(-1); err == nil {
		t.Fatal("expected error on Add(-1)")
	}
}
