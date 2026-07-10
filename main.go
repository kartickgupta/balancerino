package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/kartickgupta/balancerino/internal/config"
	"github.com/kartickgupta/balancerino/internal/middlewares"
	"github.com/kartickgupta/balancerino/internal/types"
)

func errorHandler(targetURL string) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("Error proxying request to %s: %v\n", targetURL, err)
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
	}
}

func initConfig() *config.Config {
	filePath := "config/application.yaml"
	cfg := &config.Config{}
	err := config.LoadConfig(filePath, cfg)
	if err != nil {
		log.Fatalf("[ERROR] error loading config err: %v", err)
		return nil
	}
	return cfg
}

func initLoadBalancer(cfg *config.Config) *types.LoadBalancer {
	loadBalancer := types.LoadBalancer{}
	for _, inputUrl := range cfg.Urls {
		url, err := url.Parse(inputUrl)
		if err != nil {
			log.Printf("[ERROR] Error parsing URL (%s): %v\n", inputUrl, err)
			continue
		}
		reverseProxy := httputil.NewSingleHostReverseProxy(url)
		reverseProxy.ErrorHandler = errorHandler(url.String())
		loadBalancer.Servers = append(loadBalancer.Servers, &types.BackendServer{
			Url:          url,
			ReverseProxy: reverseProxy,
			Active:       true,
		})
	}

	return &loadBalancer
}

func requestHandler(lb *types.LoadBalancer, cfg *config.Config) http.HandlerFunc {
	var requestHandler http.HandlerFunc
	requestHandler = lb.ServeHTTP

	if cfg.LoadBalancerConfig.EnableMetrics {
		requestHandler = middlewares.RecordMetrics(requestHandler)
	}
	if cfg.LoadBalancerConfig.EnableLogging {
		requestHandler = middlewares.RequestLogger(requestHandler)
	}
	return requestHandler
}

func main() {
	cfg := initConfig()
	if cfg == nil {
		fmt.Println("[ERROR] Failed to load configuration. Exiting.")
		return
	}

	urls := cfg.Urls
	if len(urls) == 0 {
		log.Fatal("[ERROR] No backend URLs provided in the configuration. Exiting.")
		return
	}

	lb := initLoadBalancer(cfg)
	if len(lb.Servers) == 0 {
		log.Fatalln("[ERROR] no valid server for balencerino. exiting.")
	}

	log.Printf("[INFO] balencerino spinning up with %d servers", lb.GetServerCount())

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Server.Port),
		Handler: requestHandler(lb, cfg),
	}

	if err := server.ListenAndServe(); err != nil {
		log.Printf("[ERROR] starting server: %v\n", err)
		return
	}
	fmt.Printf("Server started on port %s\n", cfg.Server.Port)

}
