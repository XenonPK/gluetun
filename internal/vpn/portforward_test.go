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
		provider Provider
		// name ends with [not supported] if the provider is not used as a
		// port forwarder, in which case ports can be set by hand.
		name string
	}{
		"custom": {
			provider: custom.New(nil),
			name:     "custom",
		},
		"protonvpn": {
			provider: protonvpn.New(nil, nil, nil, "", "", "", ""),
			name:     "protonvpn",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			portForwarder := getPortForwarder(testCase.provider, nil, "")

			assert.Equal(t, testCase.name, portForwarder.Name())
		})
	}
}
