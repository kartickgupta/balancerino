package middlewares

import (
	"log"
	"net/http"
	"time"
)

func RequestLogger(handler http.HandlerFunc) http.HandlerFunc {
	return func(res http.ResponseWriter, req *http.Request) {
		log.Printf("received request from: %s \n", req.URL)
		handler.ServeHTTP(res, req)
	}
}

func RecordMetrics(handler http.HandlerFunc) http.HandlerFunc {
	return func(res http.ResponseWriter, req *http.Request) {
		startTime := time.Now()
		handler.ServeHTTP(res, req)
		log.Printf("latency for request %dms \n", time.Since(startTime).Milliseconds())
	}
}
