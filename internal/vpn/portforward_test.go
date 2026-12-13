package vpn

import (
	"testing"

	"github.com/qdm12/gluetun/internal/provider/custom"
	"github.com/qdm12/gluetun/internal/provider/protonvpn"
	"github.com/stretchr/testify/assert"
)

func Test_getPortForwarder(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		provider              Provider
		portForwardingEnabled bool
		// name ends with [not supported] if the provider is not used as a
		// port forwarder, in which case ports can be set by hand.
		name string
	}{
		"custom_with_forwarding_enabled": {
			provider:              &custom.Provider{},
			portForwardingEnabled: true,
			name:                  "custom",
		},
		"custom_with_forwarding_disabled": {
			provider: &custom.Provider{},
			name:     "custom [not supported]",
		},
		"protonvpn_with_forwarding_disabled": {
			provider: &protonvpn.Provider{},
			name:     "protonvpn",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			allProviders := Providers(nil)

			portForwarder := getPortForwarder(testCase.provider, allProviders, "", testCase.portForwardingEnabled)

			assert.Equal(t, testCase.name, portForwarder.Name())
		})
	}
}
