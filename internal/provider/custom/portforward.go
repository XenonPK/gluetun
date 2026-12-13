package custom

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/qdm12/gluetun/internal/provider/utils"
)

// internalPort is where the VPN server delivers the forwarded traffic.
// The firewall redirects it to the public port, which is the one to listen on,
// so its value only matters in that the server accepts it: some refuse 0.
const internalPort = 56789

// PortForward obtains one port forwarded from the VPN gateway using NAT-PMP,
// for both TCP and UDP on the same public port.
func (p *Provider) PortForward(ctx context.Context, objects utils.PortForwardObjects) (
	internalToExternalPorts map[uint16]uint16, err error,
) {
	if objects.PortsCount == 0 {
		return nil, nil //nolint:nilnil // no port wanted is not an error
	}

	client := p.newNATPMPClient()
	defer func() { _ = client.Close() }()

	_, externalIPv4Address, err := client.ExternalAddress(ctx, objects.Gateway)
	if err != nil {
		if strings.Contains(err.Error(), "connection refused") || strings.Contains(err.Error(), "i/o timeout") {
			err = fmt.Errorf("%w - check NAT-PMP is enabled for your connection, some providers need "+
				"a username suffix such as @pf (hide.me) or +pmp", err)
		}
		return nil, fmt.Errorf("getting external IPv4 address: %w", err)
	}
	objects.Logger.Debug("gateway external IPv4 address is " + externalIPv4Address.String())

	// TCP first: its public port is then requested for UDP. Requested
	// separately, a server may give each protocol a different port.
	// Leaves the choice of the public port to the server,
	// see https://www.ietf.org/rfc/rfc6886.html#section-3.3
	const anyExternalPort = 0
	publicPort, tcpLifetime, err := addPortMapping(ctx, client, objects, "tcp", anyExternalPort)
	if err != nil {
		return nil, fmt.Errorf("adding TCP port mapping: %w", err)
	}

	udpMapped, udpLifetime, err := mapUDP(ctx, client, objects, publicPort)
	if err != nil {
		return nil, fmt.Errorf("forwarding over UDP: %w", err)
	}

	// UDP not mapped is not an error: the port is usable over TCP and an error
	// would draw another one. The port is often freed shortly after, so UDP is
	// retried at each refresh.
	p.forwarding = forwardingState{publicPort: publicPort}
	p.recordMappings(objects.Logger, min(tcpLifetime, udpLifetime), udpMapped)

	return map[uint16]uint16{internalPort: publicPort}, nil
}

// KeepPortForward refreshes the port mappings until the context is canceled,
// or until the public port can no longer be kept.
func (p *Provider) KeepPortForward(ctx context.Context,
	objects utils.PortForwardObjects,
) (err error) {
	client := p.newNATPMPClient()
	defer func() { _ = client.Close() }()

	for {
		refreshTimer := p.newTimer(refreshDelay(p.forwarding.grantedLifetime))
		select {
		case <-ctx.Done():
			refreshTimer.Stop()
			return ctx.Err()
		case <-refreshTimer.C():
		}

		err = p.refreshPortForward(ctx, client, objects)
		if err != nil {
			return fmt.Errorf("refreshing port mappings: %w", err)
		}
	}
}

// refreshDelay is the time to wait before refreshing the mappings: the refresh
// period, or less if the server granted them a shorter lifetime.
func refreshDelay(grantedLifetime time.Duration) time.Duration {
	const numerator, denominator = 3, 4
	beforeExpiry := grantedLifetime * numerator / denominator
	const refreshPeriod = 45 * time.Second
	// Limits the rate of requests to a server granting very short lifetimes.
	const minRefreshDelay = 5 * time.Second
	return min(refreshPeriod, max(beforeExpiry, minRefreshDelay))
}

func (p *Provider) refreshPortForward(ctx context.Context, client natpmpClient,
	objects utils.PortForwardObjects,
) (err error) {
	publicPort, tcpLifetime, err := addPortMapping(ctx, client, objects, "tcp", p.forwarding.publicPort)
	if err != nil {
		return fmt.Errorf("adding TCP port mapping: %w", err)
	} else if publicPort != p.forwarding.publicPort {
		return fmt.Errorf("%w: from %d to %d", utils.ErrPortForwardedChange, p.forwarding.publicPort, publicPort)
	}

	udpMapped, udpLifetime, err := mapUDP(ctx, client, objects, p.forwarding.publicPort)
	if err != nil {
		return fmt.Errorf("forwarding over UDP: %w", err)
	}
	p.recordMappings(objects.Logger, min(tcpLifetime, udpLifetime), udpMapped)
	if udpMapped {
		objects.Logger.Debug(fmt.Sprintf("port forwarded %d maintained", p.forwarding.publicPort))
	}
	return nil
}

// recordMappings records the outcome of mapping both protocols. UDP missing on
// the public port is logged as a warning once, and again as information when it
// is back, since it is retried at each refresh and the port is kept for TCP.
func (p *Provider) recordMappings(logger utils.Logger, grantedLifetime time.Duration, udpMapped bool) {
	p.forwarding.grantedLifetime = grantedLifetime
	switch {
	case !udpMapped && !p.forwarding.udpWarned:
		p.forwarding.udpWarned = true
		logger.Warn(fmt.Sprintf("external port %d is not forwarded over UDP, "+
			"keeping it for TCP and retrying UDP at each refresh", p.forwarding.publicPort))
	case !udpMapped:
		logger.Debug(fmt.Sprintf("external port %d is still not forwarded over UDP", p.forwarding.publicPort))
	case p.forwarding.udpWarned:
		p.forwarding.udpWarned = false
		logger.Info(fmt.Sprintf("external port %d is now forwarded over UDP", p.forwarding.publicPort))
	}
}

// mapUDP maps UDP on the public port given, and returns false if the server
// does not grant this public port. It also returns the lifetime granted.
func mapUDP(ctx context.Context, client natpmpClient, objects utils.PortForwardObjects,
	publicPort uint16,
) (mapped bool, lifetime time.Duration, err error) {
	assigned, lifetime, err := addPortMapping(ctx, client, objects, "udp", publicPort)
	if err != nil {
		return false, 0, fmt.Errorf("adding UDP port mapping: %w", err)
	} else if assigned == publicPort {
		return true, lifetime, nil
	}

	// A server can keep the public port of an existing mapping whatever is
	// requested, as hide.me does, so the mapping is deleted and requested again.
	err = deletePortMapping(ctx, client, objects.Gateway, "udp")
	if err != nil {
		return false, 0, fmt.Errorf("deleting UDP port mapping: %w", err)
	}

	assigned, lifetime, err = addPortMapping(ctx, client, objects, "udp", publicPort)
	if err != nil {
		return false, 0, fmt.Errorf("adding UDP port mapping: %w", err)
	}
	return assigned == publicPort, lifetime, nil
}

func addPortMapping(ctx context.Context, client natpmpClient, objects utils.PortForwardObjects,
	protocol string, requestedExternalPort uint16,
) (assignedExternalPort uint16, assignedLifetime time.Duration, err error) {
	const mappingLifetime = 60 * time.Second
	// The client only accepts a response for the internal port requested.
	_, _, assignedExternalPort, assignedLifetime, err = client.AddPortMapping(
		ctx, objects.Gateway, protocol, internalPort, requestedExternalPort, mappingLifetime)
	if err != nil {
		return 0, 0, err
	}
	if assignedLifetime != mappingLifetime {
		objects.Logger.Debug(fmt.Sprintf("assigned %s port lifetime %s differs from requested lifetime %s",
			strings.ToUpper(protocol), assignedLifetime, mappingLifetime))
	}
	return assignedExternalPort, assignedLifetime, nil
}

func deletePortMapping(ctx context.Context, client natpmpClient,
	gateway netip.Addr, protocol string,
) (err error) {
	// A mapping is deleted by requesting it with a lifetime and external port of zero,
	// see https://www.ietf.org/rfc/rfc6886.html#section-3.4
	_, _, _, _, err = client.AddPortMapping(ctx, gateway, protocol, internalPort, 0, 0) //nolint:dogsled // only the error
	return err
}

// timeTimer is the [time.Timer] implementation of the [timer] interface.
type timeTimer struct {
	timer *time.Timer
}

func (t *timeTimer) C() <-chan time.Time { return t.timer.C }

func (t *timeTimer) Stop() { t.timer.Stop() }
