package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/kartickgupta/balancerino/internal/types"
)

var loadBalancer types.LoadBalancer

func balanceLoad(w http.ResponseWriter, r *http.Request) {
	activeServer := loadBalancer.GetNextActiveServer()
	if activeServer == nil {
		http.Error(w, "No active server found", http.StatusServiceUnavailable)
		return
	}
	activeServer.ReverseProxy.ServeHTTP(w, r)
}

func errorHandler(w http.ResponseWriter, r *http.Request, err error) {
	fmt.Printf("Error proxying request: %v\n", err)
	http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
}

func main() {
	inputUrls := []string{"http://localhost:8080", "http://localhost:8081"}
	inputHostPort := "8080"
	loadBalancer.BalancingStrategy = "round-robin"

	for _, inputUrl := range inputUrls {
		url, err := url.Parse(inputUrl)
		if err != nil {
			fmt.Printf("Error parsing URL (%s): %v\n", inputUrl, err)
			continue
		}
		reverseProxy := httputil.NewSingleHostReverseProxy(url)
		reverseProxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			fmt.Printf("Error proxying request: %v\n", err)

			http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		}
		loadBalancer.Servers = append(loadBalancer.Servers, &types.BackendServer{
			Url:          url,
			ReverseProxy: reverseProxy,
			Active:       true,
		})
	}

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", inputHostPort),
		Handler: http.HandlerFunc(balanceLoad),
	}
	fmt.Printf("Starting server on port %s\n", inputHostPort)

	if err := server.ListenAndServe(); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		return
	}
	fmt.Printf("Server started on port %s\n", inputHostPort)

}
