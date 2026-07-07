package playwright

import (
	"fmt"
	"sync"

	"github.com/mxschmitt/playwright-go"
)

type BrowserPool struct {
	pw       *playwright.Playwright
	browsers []playwright.Browser
	mu       sync.Mutex
	index    int
	poolSize int
}

func NewBrowserPool(poolSize int) (*BrowserPool, error) {
	err := playwright.Install()
	if err != nil {
		return nil, fmt.Errorf("failed to install playwright driver: %w", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run playwright: %w", err)
	}

	browsers := make([]playwright.Browser, poolSize)
	for i := 0; i < poolSize; i++ {
		browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
			Headless: playwright.Bool(true),
			Args: []string{
				"--disable-dev-shm-usage",
				"--disable-gpu",
			},
		})
		if err != nil {
			for j := 0; j < i; j++ {
				_ = browsers[j].Close()
			}
			_ = pw.Stop()
			return nil, fmt.Errorf("failed to launch chromium browser %d: %w", i, err)
		}
		browsers[i] = browser
	}

	return &BrowserPool{
		pw:       pw,
		browsers: browsers,
		poolSize: poolSize,
	}, nil
}

func (p *BrowserPool) GetBrowser() playwright.Browser {
	p.mu.Lock()
	defer p.mu.Unlock()
	browser := p.browsers[p.index]
	p.index = (p.index + 1) % p.poolSize
	return browser
}

func (p *BrowserPool) Close() error {
	var firstErr error
	for _, b := range p.browsers {
		if err := b.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if err := p.pw.Stop(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
