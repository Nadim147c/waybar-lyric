//go:build linux

package libLiveLyrics

import (
	"fmt"
	"plugin"
)

// LoadProviderPlugin loads a Go plugin that exports a NewProvider function
// with the signature func() libLiveLyrics.Provider.
func LoadProviderPlugin(path string) (Provider, error) {
	p, err := plugin.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open provider plugin: %w", err)
	}
	symbol, err := p.Lookup("NewProvider")
	if err != nil {
		return nil, fmt.Errorf("lookup NewProvider in provider plugin: %w", err)
	}
	newProvider, ok := symbol.(func() Provider)
	if !ok {
		return nil, fmt.Errorf("provider plugin NewProvider has type %T, want func() libLiveLyrics.Provider", symbol)
	}
	provider := newProvider()
	if provider == nil {
		return nil, fmt.Errorf("provider plugin NewProvider returned nil")
	}
	return provider, nil
}

// LoadProviderPlugin adds a compiled Go provider plugin to the client.
func (c *Client) LoadProviderPlugin(path string) error {
	if c == nil {
		return fmt.Errorf("client is nil")
	}
	provider, err := LoadProviderPlugin(path)
	if err != nil {
		return err
	}
	if provider.Name() == "" {
		return fmt.Errorf("provider plugin returned provider with empty name")
	}
	adapted, err := adaptProviders([]Provider{provider})
	if err != nil {
		return err
	}
	c.providers = append(c.providers, adapted...)
	return nil
}
