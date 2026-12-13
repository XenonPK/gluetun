package vpn

import (
	"context"
	"fmt"

	"github.com/qdm12/gluetun/internal/constants/providers"
	"github.com/qdm12/gluetun/internal/portforward"
	"github.com/qdm12/gluetun/internal/portforward/service"
	pfutils "github.com/qdm12/gluetun/internal/provider/utils"
)

func getPortForwarder(provider Provider, allProviders Providers, //nolint:ireturn
	customPortForwarderName string, portForwardingEnabled bool,
) (portForwarder PortForwarder) {
	if customPortForwarderName != "" {
		provider = allProviders.Get(customPortForwarderName)
	}
	portForwarder, ok := provider.(PortForwarder)
	// The custom provider forwards ports using NAT-PMP only if asked to. Otherwise
	// ports can be set by hand, as with a provider without port forwarding code.
	if ok && (portForwardingEnabled || provider.Name() != providers.Custom) {
		return portForwarder
	}
	return newNoPortForwarder(provider.Name())
}

func (l *Loop) startPortForwarding(data tunnelUpData) (err error) {
	partialUpdate := portforward.Settings{
		VPNIsUp: ptrTo(true),
		Service: service.Settings{
			PortForwarder:  data.portForwarder,
			Interface:      data.vpnIntf,
			ServerName:     data.serverName,
			Hostname:       data.hostname,
			CanPortForward: data.canPortForward,
			Username:       data.username,
			Password:       data.password,
		},
	}
	return l.portForward.UpdateWith(partialUpdate)
}

func (l *Loop) stopPortForwarding() (err error) {
	partialUpdate := portforward.Settings{
		VPNIsUp: ptrTo(false),
	}
	return l.portForward.UpdateWith(partialUpdate)
}

type noPortForwarder struct {
	providerName string
}

func newNoPortForwarder(providerName string) *noPortForwarder {
	return &noPortForwarder{
		providerName: providerName,
	}
}

func (n *noPortForwarder) Name() string {
	return n.providerName + " [not supported]"
}

func (n *noPortForwarder) PortForward(context.Context, pfutils.PortForwardObjects) (
	internalToExternalPorts map[uint16]uint16, err error,
) {
	return nil, fmt.Errorf("custom port forwarding obtention is not supported: for %s", n.providerName)
}

func (n *noPortForwarder) KeepPortForward(context.Context, pfutils.PortForwardObjects) (err error) {
	return fmt.Errorf("custom port forwarding obtention is not supported: for %s", n.providerName)
}
