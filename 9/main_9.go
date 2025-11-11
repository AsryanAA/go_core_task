package main

func CubePipeline(in <-chan uint8) <-chan float64 {
	out := make(chan float64)

	go func() {
		defer close(out)

		for n := range in {
			f := float64(n)

			out <- f * f * f
		}
	}()

	return out
}
