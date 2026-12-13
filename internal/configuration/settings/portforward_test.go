package settings

import (
	"testing"

	"github.com/qdm12/gluetun/internal/constants/providers"
	"github.com/stretchr/testify/assert"
)

func Test_PortForwarding_Copy(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		settings PortForwarding
	}{
		"empty_settings": {},
		"all_fields_set": {
			settings: PortForwarding{
				Enabled:        ptrTo(true),
				Provider:       ptrTo(providers.Protonvpn),
				Filepath:       ptrTo("/tmp/gluetun/forwarded_port"),
				UpCommand:      ptrTo("echo up"),
				DownCommand:    ptrTo("echo down"),
				ListeningPorts: []uint16{8080, 8081},
				PortsCount:     2,
				Username:       "username",
				Password:       "password",
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			copied := testCase.settings.Copy()

			assert.Equal(t, testCase.settings, copied)
		})
	}
}

func Test_PortForwarding_OverrideWith(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		settings PortForwarding
		other    PortForwarding
		expected PortForwarding
	}{
		"empty_other_keeps_settings": {
			settings: PortForwarding{
				ListeningPorts: []uint16{8080, 8081},
				PortsCount:     2,
			},
			expected: PortForwarding{
				ListeningPorts: []uint16{8080, 8081},
				PortsCount:     2,
			},
		},
		"other_overrides_settings": {
			settings: PortForwarding{
				ListeningPorts: []uint16{8080},
				PortsCount:     1,
			},
			other: PortForwarding{
				ListeningPorts: []uint16{8080, 8081},
				PortsCount:     2,
			},
			expected: PortForwarding{
				ListeningPorts: []uint16{8080, 8081},
				PortsCount:     2,
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testCase.settings.OverrideWith(testCase.other)

			assert.Equal(t, testCase.expected, testCase.settings)
		})
	}
}

func Test_PortForwarding_String(t *testing.T) {
	t.Parallel()

	settings := PortForwarding{
		Enabled: ptrTo(false),
	}

	s := settings.String()

	assert.Empty(t, s)
}

func Test_PortForwarding_Validate(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		settings    PortForwarding
		vpnProvider string
		errMessage  string
	}{
		"disabled": {
			settings: PortForwarding{
				Enabled: new(false),
			},
			vpnProvider: providers.Mullvad,
		},
		"unsupported_provider": {
			settings: PortForwarding{
				Enabled:        new(true),
				Provider:       new(""),
				Filepath:       new(""),
				ListeningPorts: []uint16{0},
				PortsCount:     1,
			},
			vpnProvider: providers.Mullvad,
			errMessage:  "port forwarding cannot be enabled",
		},
		"custom": {
			settings: PortForwarding{
				Enabled:        new(true),
				Provider:       new(""),
				Filepath:       new(""),
				ListeningPorts: []uint16{0},
				PortsCount:     1,
			},
			vpnProvider: providers.Custom,
		},
		"custom_with_two_ports": {
			settings: PortForwarding{
				Enabled:        new(true),
				Provider:       new(""),
				Filepath:       new(""),
				ListeningPorts: []uint16{0},
				PortsCount:     2,
			},
			vpnProvider: providers.Custom,
			errMessage:  "ports count too high: 2 > 1",
		},
		"custom_forwarding_with_another_vpn_provider": {
			settings: PortForwarding{
				Enabled:        new(true),
				Provider:       new(providers.Custom),
				Filepath:       new(""),
				ListeningPorts: []uint16{0},
				PortsCount:     1,
			},
			vpnProvider: providers.Mullvad,
			errMessage: "port forwarding cannot be enabled: " +
				"provider custom can only be used with VPN service provider custom, not mullvad",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := testCase.settings.Validate(testCase.vpnProvider)

			if testCase.errMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, testCase.errMessage)
			}
		})
	}
}
