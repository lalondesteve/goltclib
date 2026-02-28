package decoder

import (
	"sync"
	"testing"
	"time"
)

func TestDecoderConcurrentAccess(t *testing.T) {
	d := NewDecoder(DecoderConfig{
		SampleRate: 48000,
	})

	var wg sync.WaitGroup

	// Simulate audio thread writing samples
	wg.Add(1)
	go func() {
		defer wg.Done()
		samples := make([]float32, 1024)
		for i := 0; i < 1000; i++ {
			d.ProcessSamples(samples)
			time.Sleep(1 * time.Millisecond)
		}
	}()

	// Simulate UI thread reading timecode
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5000; i++ {
			_ = d.GetTimecode()
			time.Sleep(200 * time.Microsecond)
		}
	}()

	wg.Wait()
}
