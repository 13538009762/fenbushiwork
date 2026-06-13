package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func initNacos() {
	// Register to Nacos using HTTP API to avoid SDK dependency conflicts
	url := "http://127.0.0.1:8848/nacos/v1/ns/instance?serviceName=gateway-service&ip=127.0.0.1&port=8080"
	var err error
	var resp *http.Response
	for i := 0; i < 15; i++ {
		resp, err = http.Post(url, "application/x-www-form-urlencoded", nil)
		if err == nil && resp.StatusCode == 200 {
			break
		}
		log.Printf("Failed to register gateway to Nacos, retrying in 2s... (%v)", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil || resp.StatusCode != 200 {
		log.Fatalf("Failed to register gateway to Nacos after retries: %v", err)
	}
	log.Println("Gateway registered to Nacos.")
}

func getServiceUrl(serviceName string) (string, error) {
	portMap := map[string]int{
		"auth-service":           8081,
		"proposal-service":       8082,
		"chain-interact-service": 8083,
	}
	port, ok := portMap[serviceName]
	if !ok {
		return "", fmt.Errorf("service not found")
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port), nil
}

func proxyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		var targetService string
		if strings.HasPrefix(path, "/api/v1/auth") {
			targetService = "auth-service"
		} else if strings.HasPrefix(path, "/api/v1/proposals") || strings.HasPrefix(path, "/api/v1/vote") || strings.HasPrefix(path, "/api/v1/whitelist") || strings.HasPrefix(path, "/api/v1/block") {
			targetService = "proposal-service"
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "API route not found in gateway"})
			c.Abort()
			return
		}

		targetUrlStr, err := getServiceUrl(targetService)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": fmt.Sprintf("Service %s unavailable: %v", targetService, err)})
			c.Abort()
			return
		}

		targetUrl, _ := url.Parse(targetUrlStr)
		proxy := httputil.NewSingleHostReverseProxy(targetUrl)

		// 去掉 ModifyResponse 中的重复 CORS 注入。
		// CORS 统一由 Gin 的 cors.New() 中间件处理，在 Gateway 层面一次性搞定。
		// 如果上游服务也设置了 CORS 头，下面的 ModifyResponse 负责把它清掉，防止重复。
		proxy.ModifyResponse = func(resp *http.Response) error {
			// 删除上游服务可能自带的 CORS 头，由 Gateway 的 Gin 中间件统一提供
			resp.Header.Del("Access-Control-Allow-Origin")
			resp.Header.Del("Access-Control-Allow-Methods")
			resp.Header.Del("Access-Control-Allow-Headers")
			return nil
		}

		// Update headers for proxying
		c.Request.Host = targetUrl.Host

		proxy.ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}

func main() {
	initNacos()

	r := gin.Default()

	// 统一 CORS 处理：只在 Gateway 这一层设置，不重复
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	r.Use(cors.New(config))

	// Catch-all route for proxying
	r.Any("/api/v1/*path", proxyMiddleware())

	log.Println("Gateway Service started on :8080")
	r.Run(":8080")
}
