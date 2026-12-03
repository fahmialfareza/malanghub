package cache

import (
	"sync"
	"time"
)

// localCounters is Incr's fallback when Redis is unavailable.
var localCounters = struct {
	sync.Mutex
	m       map[string]localCounter
	inserts int
}{m: map[string]localCounter{}}

type localCounter struct {
	n       int64
	expires time.Time
}

// sweepEvery bounds memory: expired counters are dropped every this many
// new keys.
const sweepEvery = 1024

func localIncr(k string, ttl time.Duration) int64 {
	now := time.Now()
	localCounters.Lock()
	defer localCounters.Unlock()

	c, ok := localCounters.m[k]
	if !ok || (!c.expires.IsZero() && now.After(c.expires)) {
		c = localCounter{}
		if ttl > 0 {
			c.expires = now.Add(ttl)
		}
		localCounters.inserts++
		if localCounters.inserts%sweepEvery == 0 {
			for key, v := range localCounters.m {
				if !v.expires.IsZero() && now.After(v.expires) {
					delete(localCounters.m, key)
				}
			}
		}
	}
	c.n++
	localCounters.m[k] = c
	return c.n
}
