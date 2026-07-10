package types

import (
	"log"
	"net/http"
	"sync"

	"github.com/kartickgupta/balancerino/internal/strategy"
)

type LoadBalancer struct {
	Servers           []*BackendServer
	currentIndex      int32
	BalancingStrategy strategy.Strategy
	mu                sync.Mutex
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	activeServer := lb.GetNextActiveServer()
	if activeServer == nil {
		http.Error(w, "No active server found", http.StatusServiceUnavailable)
		return
	}
	activeServer.ReverseProxy.ServeHTTP(w, r)
}

func (lb *LoadBalancer) nextIndex() int32 {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	return (lb.currentIndex + 1) % int32(len(lb.Servers))
}

func (lb *LoadBalancer) SetCurrentIndex(idx int32) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	lb.currentIndex = idx
}

func (lb *LoadBalancer) GetServerCount() int {
	return len(lb.Servers)
}

func (lb *LoadBalancer) GetNextActiveServer() *BackendServer {
	nextIndex := lb.nextIndex()
	limit := nextIndex + int32(lb.GetServerCount())

	log.Println("nextIndex: ", nextIndex, " and limit: ", limit)

	for i := nextIndex; i < limit; i++ {
		idx := i % int32(lb.GetServerCount())
		if lb.Servers[idx].IsActive() {
			if nextIndex != idx {
				lb.SetCurrentIndex(idx)
			}
			return lb.Servers[idx]
		}
	}
	return nil
}
