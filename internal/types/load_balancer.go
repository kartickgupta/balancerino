package types

import "sync/atomic"

type LoadBalancer struct {
	Servers           []*BackendServer
	currentIndex      int32
	BalancingStrategy string
}

func (lb *LoadBalancer) nextIndex() int32 {
	return atomic.AddInt32(&lb.currentIndex, 1) % int32(len(lb.Servers))
}

func (lb *LoadBalancer) GetServerCount() int {
	return len(lb.Servers)
}

func (lb *LoadBalancer) GetNextActiveServer() *BackendServer {
	nextIndex := lb.nextIndex()
	limit := nextIndex + int32(lb.GetServerCount())

	for i := nextIndex; i < limit; i++ {
		idx := i % int32(lb.GetServerCount())
		if lb.Servers[idx].IsActive() {
			if nextIndex != idx {
				atomic.StoreInt32(&lb.currentIndex, idx)
			}
			return lb.Servers[idx]
		}
	}
	return nil
}
