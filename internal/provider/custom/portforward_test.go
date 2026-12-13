package custom

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/qdm12/gluetun/internal/provider/utils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func Test_Provider_PortForward(t *testing.T) {
	t.Parallel()

	errTimeout := errors.New("read udp: i/o timeout")
	errRefused := errors.New("read udp: connection refused")
	errUnauthorized := errors.New("result code: not authorized")
	errResources := errors.New("result code: out of resources")

	testCases := map[string]struct {
		makeProvider func(ctx context.Context, ctrl *gomock.Controller) (
			provider *Provider, objects utils.PortForwardObjects)
		expectedPorts map[uint16]uint16
		expectedState forwardingState
		errTarget     error
		errMessage    string
	}{
		"no_port_wanted": {
			makeProvider: func(_ context.Context, _ *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				// No client factory, so that creating a client fails the test, as none is expected.
				provider = &Provider{}
				objects = utils.PortForwardObjects{Gateway: gateway}
				return provider, objects
			},
		},
		"gateway_timeout": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).Return(time.Duration(0), netip.Addr{}, errTimeout)
				client.EXPECT().Close().Return(nil)
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			errTarget:  errTimeout,
			errMessage: "read udp: i/o timeout - check NAT-PMP is enabled for your connection",
		},
		"gateway_refusing_connection": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).Return(time.Duration(0), netip.Addr{}, errRefused)
				client.EXPECT().Close().Return(nil)
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			errTarget:  errRefused,
			errMessage: "read udp: connection refused - check NAT-PMP is enabled for your connection",
		},
		"gateway_error": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).Return(time.Duration(0), netip.Addr{}, errUnauthorized)
				client.EXPECT().Close().Return(nil)
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			errTarget:  errUnauthorized,
			errMessage: "getting external IPv4 address",
		},
		"tcp_mapping_error": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(0), uint16(0), time.Duration(0), errResources)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			errTarget:  errResources,
			errMessage: "adding TCP port mapping",
		},
		"udp_mapping_error": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(0), uint16(0), time.Duration(0), errResources)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			errTarget:  errResources,
			errMessage: "adding UDP port mapping",
		},
		"new_mappings": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			expectedPorts: map[uint16]uint16{56789: 40000},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
		},
		"public_port_equal_to_internal_port": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(56789), time.Minute, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(56789), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(56789), time.Minute, nil)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			expectedPorts: map[uint16]uint16{56789: 56789},
			expectedState: forwardingState{publicPort: 56789, grantedLifetime: time.Minute},
		},
		"shortest_lifetime_kept": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), 2*time.Minute, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), 30*time.Second, nil)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				logger.EXPECT().Debug("assigned TCP port lifetime 2m0s differs from requested lifetime 1m0s")
				logger.EXPECT().Debug("assigned UDP port lifetime 30s differs from requested lifetime 1m0s")
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			expectedPorts: map[uint16]uint16{56789: 40000},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: 30 * time.Second},
		},
		"udp_mapping_moved_to_the_tcp_port": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				gomock.InOrder(
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50000), time.Minute, nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(0), time.Duration(0)).
						Return(time.Duration(0), uint16(56789), uint16(0), time.Duration(0), nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil),
				)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			expectedPorts: map[uint16]uint16{56789: 40000},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
		},
		"udp_port_held": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				gomock.InOrder(
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50000), time.Minute, nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(0), time.Duration(0)).
						Return(time.Duration(0), uint16(56789), uint16(0), time.Duration(0), nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50001), time.Minute, nil),
				)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				logger.EXPECT().Warn("external port 40000 is not forwarded over UDP, " +
					"keeping it for TCP and retrying UDP at each refresh")
				provider = &Provider{
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			expectedPorts: map[uint16]uint16{56789: 40000},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute, udpWarned: true},
		},
		"udp_port_held_on_a_new_public_port": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().ExternalAddress(ctx, gateway).
					Return(time.Duration(0), netip.AddrFrom4([4]byte{198, 51, 100, 1}), nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(0), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				gomock.InOrder(
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50000), time.Minute, nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(0), time.Duration(0)).
						Return(time.Duration(0), uint16(56789), uint16(0), time.Duration(0), nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50001), time.Minute, nil),
				)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("gateway external IPv4 address is 198.51.100.1")
				logger.EXPECT().Warn("external port 40000 is not forwarded over UDP, " +
					"keeping it for TCP and retrying UDP at each refresh")
				provider = &Provider{
					// What a previous public port left behind is forgotten.
					forwarding:      forwardingState{publicPort: 39000, grantedLifetime: 2 * time.Minute, udpWarned: true},
					newNATPMPClient: func() natpmpClient { return client },
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects
			},
			expectedPorts: map[uint16]uint16{56789: 40000},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute, udpWarned: true},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx := t.Context()

			provider, objects := testCase.makeProvider(ctx, ctrl)

			ports, err := provider.PortForward(ctx, objects)

			if testCase.errMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, testCase.errMessage)
			}
			if testCase.errTarget != nil {
				assert.ErrorIs(t, err, testCase.errTarget)
			}
			assert.Equal(t, testCase.expectedPorts, ports)
			assert.Equal(t, testCase.expectedState, provider.forwarding)
		})
	}
}

func Test_Provider_KeepPortForward(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		// makeProvider also returns the delays of the timers created, which are
		// the timers it hands out in order, with cancel stopping the call under test.
		makeProvider func(ctx context.Context, cancel context.CancelFunc, ctrl *gomock.Controller) (
			provider *Provider, objects utils.PortForwardObjects, timerDelays *[]time.Duration)
		expectedDelays []time.Duration
		expectedState  forwardingState
		errTarget      error
		errMessage     string
	}{
		"canceled_while_waiting": {
			makeProvider: func(_ context.Context, cancel context.CancelFunc, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects, timerDelays *[]time.Duration,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().Close().Return(nil)
				canceling := NewMocktimer(ctrl)
				canceling.EXPECT().C().DoAndReturn(func() <-chan time.Time {
					cancel()
					return nil
				})
				canceling.EXPECT().Stop()
				timers := [...]*Mocktimer{canceling}
				timerDelays = new([]time.Duration)
				provider = &Provider{
					forwarding:      forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
					newNATPMPClient: func() natpmpClient { return client },
					newTimer: func(duration time.Duration) timer {
						*timerDelays = append(*timerDelays, duration)
						return timers[len(*timerDelays)-1]
					},
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, objects, timerDelays
			},
			expectedDelays: []time.Duration{45 * time.Second},
			expectedState:  forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
			errTarget:      context.Canceled,
			errMessage:     "context canceled",
		},
		"refreshed_with_a_shorter_lifetime_until_canceled": {
			makeProvider: func(ctx context.Context, cancel context.CancelFunc, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects, timerDelays *[]time.Duration,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), 30*time.Second, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), 30*time.Second, nil)
				client.EXPECT().Close().Return(nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("assigned TCP port lifetime 30s differs from requested lifetime 1m0s")
				logger.EXPECT().Debug("assigned UDP port lifetime 30s differs from requested lifetime 1m0s")
				logger.EXPECT().Debug("port forwarded 40000 maintained")
				fired := make(chan time.Time)
				close(fired)
				firing := NewMocktimer(ctrl)
				firing.EXPECT().C().Return(fired)
				canceling := NewMocktimer(ctrl)
				canceling.EXPECT().C().DoAndReturn(func() <-chan time.Time {
					cancel()
					return nil
				})
				canceling.EXPECT().Stop()
				timers := [...]*Mocktimer{firing, canceling}
				timerDelays = new([]time.Duration)
				provider = &Provider{
					forwarding:      forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
					newNATPMPClient: func() natpmpClient { return client },
					newTimer: func(duration time.Duration) timer {
						*timerDelays = append(*timerDelays, duration)
						return timers[len(*timerDelays)-1]
					},
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, objects, timerDelays
			},
			expectedDelays: []time.Duration{45 * time.Second, 22500 * time.Millisecond},
			expectedState:  forwardingState{publicPort: 40000, grantedLifetime: 30 * time.Second},
			errTarget:      context.Canceled,
			errMessage:     "context canceled",
		},
		"refresh_error": {
			makeProvider: func(ctx context.Context, _ context.CancelFunc, ctrl *gomock.Controller) (
				provider *Provider, objects utils.PortForwardObjects, timerDelays *[]time.Duration,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client := NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(41000), time.Minute, nil)
				client.EXPECT().Close().Return(nil)
				fired := make(chan time.Time)
				close(fired)
				firing := NewMocktimer(ctrl)
				firing.EXPECT().C().Return(fired)
				timers := [...]*Mocktimer{firing}
				timerDelays = new([]time.Duration)
				provider = &Provider{
					forwarding:      forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
					newNATPMPClient: func() natpmpClient { return client },
					newTimer: func(duration time.Duration) timer {
						*timerDelays = append(*timerDelays, duration)
						return timers[len(*timerDelays)-1]
					},
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, objects, timerDelays
			},
			expectedDelays: []time.Duration{45 * time.Second},
			expectedState:  forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
			errTarget:      utils.ErrPortForwardedChange,
			errMessage:     "external port changed: from 40000 to 41000",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			provider, objects, timerDelays := testCase.makeProvider(ctx, cancel, ctrl)

			err := provider.KeepPortForward(ctx, objects)

			if testCase.errMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, testCase.errMessage)
			}
			if testCase.errTarget != nil {
				assert.ErrorIs(t, err, testCase.errTarget)
			}
			assert.Equal(t, testCase.expectedDelays, *timerDelays)
			assert.Equal(t, testCase.expectedState, provider.forwarding)
		})
	}
}

func Test_refreshDelay(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		grantedLifetime time.Duration
		delay           time.Duration
	}{
		"requested_lifetime": {
			grantedLifetime: time.Minute,
			delay:           45 * time.Second,
		},
		"longer_lifetime": {
			grantedLifetime: time.Hour,
			delay:           45 * time.Second,
		},
		"shorter_lifetime": {
			grantedLifetime: 30 * time.Second,
			delay:           22500 * time.Millisecond,
		},
		"near_zero_lifetime": {
			grantedLifetime: time.Millisecond,
			delay:           5 * time.Second,
		},
		"no_lifetime": {
			delay: 5 * time.Second,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			delay := refreshDelay(testCase.grantedLifetime)

			assert.Equal(t, testCase.delay, delay)
		})
	}
}

func Test_Provider_refreshPortForward(t *testing.T) {
	t.Parallel()

	errResources := errors.New("result code: out of resources")

	testCases := map[string]struct {
		makeProvider func(ctx context.Context, ctrl *gomock.Controller) (
			provider *Provider, client *MocknatpmpClient, objects utils.PortForwardObjects)
		expectedState forwardingState
		errTarget     error
		errMessage    string
	}{
		"tcp_mapping_error": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, client *MocknatpmpClient, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client = NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(0), uint16(0), time.Duration(0), errResources)
				provider = &Provider{
					forwarding: forwardingState{publicPort: 40000},
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, client, objects
			},
			expectedState: forwardingState{publicPort: 40000},
			errTarget:     errResources,
			errMessage:    "adding TCP port mapping",
		},
		"tcp_port_changed": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, client *MocknatpmpClient, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client = NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(41000), time.Minute, nil)
				provider = &Provider{
					forwarding: forwardingState{publicPort: 40000},
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, client, objects
			},
			expectedState: forwardingState{publicPort: 40000},
			errTarget:     utils.ErrPortForwardedChange,
			errMessage:    "external port changed: from 40000 to 41000",
		},
		"udp_port_freed": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, client *MocknatpmpClient, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client = NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Info("external port 40000 is now forwarded over UDP")
				logger.EXPECT().Debug("port forwarded 40000 maintained")
				provider = &Provider{
					forwarding: forwardingState{publicPort: 40000, udpWarned: true},
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, client, objects
			},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
		},
		"udp_deletion_error": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, client *MocknatpmpClient, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client = NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(50000), time.Minute, nil)
				client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(0), time.Duration(0)).
					Return(time.Duration(0), uint16(0), uint16(0), time.Duration(0), errResources)
				provider = &Provider{
					forwarding: forwardingState{publicPort: 40000},
				}
				objects = utils.PortForwardObjects{Gateway: gateway, PortsCount: 1}
				return provider, client, objects
			},
			expectedState: forwardingState{publicPort: 40000},
			errTarget:     errResources,
			errMessage:    "deleting UDP port mapping",
		},
		"udp_still_on_another_port": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, client *MocknatpmpClient, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client = NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				gomock.InOrder(
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50000), time.Minute, nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(0), time.Duration(0)).
						Return(time.Duration(0), uint16(56789), uint16(0), time.Duration(0), nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50001), time.Minute, nil),
				)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Warn("external port 40000 is not forwarded over UDP, " +
					"keeping it for TCP and retrying UDP at each refresh")
				provider = &Provider{
					forwarding: forwardingState{publicPort: 40000},
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, client, objects
			},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute, udpWarned: true},
		},
		"udp_still_not_forwarded": {
			makeProvider: func(ctx context.Context, ctrl *gomock.Controller) (
				provider *Provider, client *MocknatpmpClient, objects utils.PortForwardObjects,
			) {
				gateway := netip.AddrFrom4([4]byte{10, 0, 0, 1})
				client = NewMocknatpmpClient(ctrl)
				client.EXPECT().AddPortMapping(ctx, gateway, "tcp", uint16(56789), uint16(40000), time.Minute).
					Return(time.Duration(0), uint16(56789), uint16(40000), time.Minute, nil)
				gomock.InOrder(
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50000), time.Minute, nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(0), time.Duration(0)).
						Return(time.Duration(0), uint16(56789), uint16(0), time.Duration(0), nil),
					client.EXPECT().AddPortMapping(ctx, gateway, "udp", uint16(56789), uint16(40000), time.Minute).
						Return(time.Duration(0), uint16(56789), uint16(50001), time.Minute, nil),
				)
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("external port 40000 is still not forwarded over UDP")
				provider = &Provider{
					forwarding: forwardingState{publicPort: 40000, udpWarned: true},
				}
				objects = utils.PortForwardObjects{Logger: logger, Gateway: gateway, PortsCount: 1}
				return provider, client, objects
			},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute, udpWarned: true},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx := t.Context()

			provider, client, objects := testCase.makeProvider(ctx, ctrl)

			err := provider.refreshPortForward(ctx, client, objects)

			if testCase.errMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, testCase.errMessage)
			}
			if testCase.errTarget != nil {
				assert.ErrorIs(t, err, testCase.errTarget)
			}
			assert.Equal(t, testCase.expectedState, provider.forwarding)
		})
	}
}

func Test_Provider_recordMappings(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		makeProvider  func(ctrl *gomock.Controller) (*Provider, utils.Logger)
		udpMapped     bool
		expectedState forwardingState
	}{
		"udp_mapped": {
			makeProvider: func(_ *gomock.Controller) (*Provider, utils.Logger) {
				provider := &Provider{
					forwarding: forwardingState{publicPort: 40000},
				}
				return provider, nil
			},
			udpMapped:     true,
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
		},
		"udp_mapped_again": {
			makeProvider: func(ctrl *gomock.Controller) (*Provider, utils.Logger) {
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Info("external port 40000 is now forwarded over UDP")
				provider := &Provider{
					forwarding: forwardingState{publicPort: 40000, udpWarned: true},
				}
				return provider, logger
			},
			udpMapped:     true,
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute},
		},
		"udp_not_mapped": {
			makeProvider: func(ctrl *gomock.Controller) (*Provider, utils.Logger) {
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Warn("external port 40000 is not forwarded over UDP, " +
					"keeping it for TCP and retrying UDP at each refresh")
				provider := &Provider{
					forwarding: forwardingState{publicPort: 40000},
				}
				return provider, logger
			},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute, udpWarned: true},
		},
		"udp_still_not_mapped": {
			makeProvider: func(ctrl *gomock.Controller) (*Provider, utils.Logger) {
				logger := NewMockLogger(ctrl)
				logger.EXPECT().Debug("external port 40000 is still not forwarded over UDP")
				provider := &Provider{
					forwarding: forwardingState{publicPort: 40000, udpWarned: true},
				}
				return provider, logger
			},
			expectedState: forwardingState{publicPort: 40000, grantedLifetime: time.Minute, udpWarned: true},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)

			provider, logger := testCase.makeProvider(ctrl)

			provider.recordMappings(logger, time.Minute, testCase.udpMapped)

			assert.Equal(t, testCase.expectedState, provider.forwarding)
		})
	}
}
