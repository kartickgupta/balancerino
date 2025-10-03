package types

import (
	"net/http/httputil"
	"net/url"
	"sync"
)

type BackendServer struct {
	Url          *url.URL
	Active       bool
	mutex        sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

func (s *BackendServer) IsActive() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.Active
}

func (s *BackendServer) SetActive(active bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.Active = active
}
