package main

import (
	"crypto/tls"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"time"
)

func main() {
	proxies := []string{"http://vendor-a.crawlers.svc.cluster.local:3128",
		"http://vendor-b.crawlers.svc.cluster.local:3128",
		"http://vendor-c.crawlers.svc.cluster.local:3128"}
	targets := []string{"http://httpbin.org/uuid", "https://httpbin.org/headers"}

	for {
		p := proxies[rand.Intn(len(proxies))]
		t := targets[rand.Intn(len(targets))]
		proxyURL, _ := url.Parse(p)
		client := &http.Client{
			Transport: &http.Transport{
				Proxy:           http.ProxyURL(proxyURL),
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
			Timeout: 5 * time.Second,
		}
		resp, err := client.Get(t)
		if err == nil {
			fmt.Printf("req via %s to %s -> %d\n", p, t, resp.StatusCode)
			resp.Body.Close()
		}
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
	}
}
