//go:build !linux

package libLiveLyrics

import "errors"

// LoadProviderPlugin is unavailable on platforms where Go's plugin package is
// not supported.
func LoadProviderPlugin(string) (Provider, error) {
	return nil, errors.New("Go provider plugins are only supported on Linux")
}

// LoadProviderPlugin adds a compiled Go provider plugin to the client.
func (c *Client) LoadProviderPlugin(string) error {
	return errors.New("Go provider plugins are only supported on Linux")
}
