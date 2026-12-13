package custom

import (
	"time"

	"github.com/qdm12/gluetun/internal/constants/providers"
	"github.com/qdm12/gluetun/internal/natpmp"
	"github.com/qdm12/gluetun/internal/provider/common"
	"github.com/qdm12/gluetun/internal/provider/utils"
)

type Provider struct {
	extractor Extractor
	common.Fetcher

	// Port forwarding
	newNATPMPClient func() natpmpClient
	newTimer        func(duration time.Duration) timer
	forwarding      forwardingState
}

// forwardingState is what port forwarding remembers between its calls.
type forwardingState struct {
	publicPort      uint16
	grantedLifetime time.Duration // shortest of the current mappings
	udpWarned       bool          // the lack of UDP on the public port was logged as a warning
}

func New(extractor Extractor) *Provider {
	return &Provider{
		extractor:       extractor,
		Fetcher:         utils.NewNoFetcher(providers.Custom),
		newNATPMPClient: func() natpmpClient { return natpmp.New() },
		newTimer: func(duration time.Duration) timer {
			return &timeTimer{timer: time.NewTimer(duration)}
		},
	}
}

func (p *Provider) Name() string {
	return providers.Custom
}
