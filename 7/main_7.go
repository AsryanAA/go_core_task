package main

func MergeChannels(channels ...<-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		done := make(chan struct{})
		for _, ch := range channels {
			go func(c <-chan int) {
				for v := range c {
					out <- v
				}

				done <- struct{}{}
			}(ch)
		}

		for range channels {
			<-done
		}
	}()

	return out
}
