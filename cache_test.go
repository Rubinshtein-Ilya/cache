package cache

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestTTLAndRace(t *testing.T) {
	c := New()
	defer c.Close()
	c.Set("a", 42, 50*time.Millisecond)
	if v, err := c.Get("a"); err != nil || v != 42 {
		t.Fatal(v, err)
	}
	time.Sleep(60 * time.Millisecond)
	if _, err := c.Get("a"); err == nil {
		t.Fatal("not expired")
	}
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() { k := strconv.Itoa(i % 5); c.Set(k, i, time.Millisecond); c.Get(k); c.Delete(k) })
	}
	wg.Wait()
}
