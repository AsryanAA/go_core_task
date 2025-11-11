package main

import (
	"errors"
)

type SemaphoreWaitGroup struct {
	sem    chan struct{}
	count  int
	closed bool
}

func NewSemaphoreWaitGroup() *SemaphoreWaitGroup {
	return &SemaphoreWaitGroup{
		sem: make(chan struct{}, 1), // буфер 1 для защиты count
	}
}

func (wg *SemaphoreWaitGroup) Add(n int) error {
	if n < 0 {
		return errors.New("add: n must be >= 0")
	}

	wg.sem <- struct{}{} // захватываем семафор
	defer func() {
		<-wg.sem
	}() // освобождаем

	if wg.closed {
		return errors.New("add on closed WaitGroup")
	}

	wg.count += n
	return nil
}

func (wg *SemaphoreWaitGroup) Done() error {
	wg.sem <- struct{}{}

	defer func() {
		<-wg.sem
	}()

	if wg.count <= 0 {
		return errors.New("done called more times than Add")
	}

	wg.count--

	return nil
}

func (wg *SemaphoreWaitGroup) Wait() {
	for {
		wg.sem <- struct{}{}

		if wg.count == 0 {
			<-wg.sem
			return
		}

		<-wg.sem
	}
}
