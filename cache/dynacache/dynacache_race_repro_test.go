package dynacache

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/gohugoio/hugo/common/loggers"
)

func TestCachePartitionsConcurrentAccessAndNonStringKeys(t *testing.T) {
	c := New(Options{
		Log:           loggers.NewDefault(),
		CheckInterval: time.Hour,
	})
	defer c.Stop()

	// 1. Registering a non-string-keyed Partition[int, string] must not cause Cache.Keys() to panic
	// with an unchecked interface conversion on keysProvider.
	intPart := GetOrCreatePartition[int, string](c, "/intp/p1", OptionsPartition{Weight: 10})
	_, _ = intPart.GetOrCreate(42, func(k int) (string, error) { return "forty-two", nil })
	strPart := GetOrCreatePartition[string, string](c, "/strp/p1", OptionsPartition{Weight: 10})
	_, _ = strPart.GetOrCreate("k1", func(k string) (string, error) { return "v1", nil })

	keys := c.Keys(nil)
	if len(keys) == 0 {
		t.Fatalf("expected at least the string-partition key, got %v", keys)
	}

	// 2. Concurrent GetOrCreatePartition with Keys / ClearMatching / ClearOnRebuild
	// must not race on c.partitions.
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		for i := 0; i < 60; i++ {
			name := fmt.Sprintf("/conc/p%d", i)
			_ = GetOrCreatePartition[string, string](c, name, OptionsPartition{Weight: 10})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 60; i++ {
			_ = c.Keys(nil)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			c.ClearMatching(nil, func(k, v any) bool { return false })
			c.ClearOnRebuild(nil)
		}
	}()
	wg.Wait()
}
