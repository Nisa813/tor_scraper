package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/net/proxy"
)

const (
	torAddr     = "127.0.0.1:9050"
	targetFile  = "targets.yaml"
	htmlDir     = "outputs/html"
	shotDir     = "outputs/screenshots"
	reportFile  = "scan_report.log"
	workerCount = 3
)

func mustDirs() {
	os.MkdirAll(htmlDir, 0755)
	os.MkdirAll(shotDir, 0755)
}

func sanitizeFilename(url string) string {
	r := strings.NewReplacer(
		"https://", "",
		"http://", "",
		"/", "_",
		".", "_",
	)
	return r.Replace(url)
}

func readTargets(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var targets []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			targets = append(targets, line)
		}
	}
	return targets, scanner.Err()
}

func createTorClient() (*http.Client, error) {
	dialer, err := proxy.SOCKS5(
		"tcp",
		torAddr,
		nil,
		&net.Dialer{},
	)
	if err != nil {
		return nil, err
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.Dial(network, addr)
		},
	}

	return &http.Client{
		Transport: transport,
		Timeout:   40 * time.Second,
	}, nil
}

func takeScreenshot(url string) error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ProxyServer("socks5://127.0.0.1:9050"),
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var buf []byte

	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.Sleep(8*time.Second),
		chromedp.FullScreenshot(&buf, 90),
	)
	if err != nil {
		return err
	}

	filename := fmt.Sprintf(
		"%s/%s.png",
		shotDir,
		sanitizeFilename(url),
	)

	return os.WriteFile(filename, buf, 0644)
}

func worker(
	id int,
	wg *sync.WaitGroup,
	jobs <-chan string,
	client *http.Client,
	report *log.Logger,
) {
	defer wg.Done()

	for url := range jobs {
		log.Printf("[W%d] Scanning: %s\n", id, url)

		resp, err := client.Get(url)
		if err != nil {
			log.Printf("[ERR] %s -> %v\n", url, err)
			report.Printf("[ERR] %s -> %v\n", url, err)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Printf("[ERR] %s -> body read error\n", url)
			report.Printf("[ERR] %s -> body read error\n", url)
			continue
		}

		htmlFile := fmt.Sprintf(
			"%s/%s.html",
			htmlDir,
			sanitizeFilename(url),
		)
		os.WriteFile(htmlFile, body, 0644)

		log.Printf("[OK] %s -> HTML saved\n", url)
		report.Printf("[OK] %s -> HTML saved\n", url)

		if err := takeScreenshot(url); err != nil {
			log.Printf("[WARN] Screenshot failed: %s -> %v\n", url, err)
			report.Printf("[WARN] Screenshot failed: %s -> %v\n", url, err)
		} else {
			log.Printf("[SHOT] Screenshot taken: %s\n", url)
			report.Printf("[SHOT] Screenshot taken: %s\n", url)
		}
	}
}

func main() {
	log.Println("[*] TOR Scraper başladı")

	mustDirs()

	reportFH, err := os.Create(reportFile)
	if err != nil {
		log.Fatal("Rapor dosyası oluşturulamadı:", err)
	}
	defer reportFH.Close()
	report := log.New(reportFH, "", log.LstdFlags)

	targets, err := readTargets(targetFile)
	if err != nil {
		log.Fatal("Targets okunamadı:", err)
	}

	client, err := createTorClient()
	if err != nil {
		log.Fatal("Tor client oluşturulamadı:", err)
	}

	jobs := make(chan string)
	wg := &sync.WaitGroup{}

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(i, wg, jobs, client, report)
	}

	for _, url := range targets {
		jobs <- url
	}
	close(jobs)

	wg.Wait()
	log.Println("[*] Tarama tamamlandı")
}
