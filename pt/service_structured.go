package pt

import (
	"context"
	"strconv"

	"github.com/oneclickvirt/pingtest/model"
)

// InternationalICMPTargets returns a representative non-China target set for
// English and explicitly international runs.
func InternationalICMPTargets() []ICMPTarget {
	targets := []ICMPTarget{
		{ID: "cloudflare", Name: "Cloudflare", Host: "1.1.1.1", IPVersion: "ipv4"},
		{ID: "google", Name: "Google", Host: "8.8.8.8", IPVersion: "ipv4"},
		{ID: "quad9", Name: "Quad9", Host: "9.9.9.9", IPVersion: "ipv4"},
	}
	return append(targets, TelegramICMPTargets()...)
}

// IPv6InternationalICMPTargets returns the IPv6 equivalents used by
// international Ping on hosts without IPv4 egress.
func IPv6InternationalICMPTargets() []ICMPTarget {
	targets := []ICMPTarget{
		{ID: "cloudflare", Name: "Cloudflare", Host: "2606:4700:4700::1111", IPVersion: "ipv6"},
		{ID: "google", Name: "Google", Host: "2001:4860:4860::8888", IPVersion: "ipv6"},
		{ID: "quad9", Name: "Quad9", Host: "2620:fe::fe", IPVersion: "ipv6"},
	}
	return append(targets, IPv6TelegramICMPTargets()...)
}

func RunInternationalICMPProbes(ctx context.Context, config ICMPProbeConfig) []ICMPResult {
	return RunICMPProbes(ctx, InternationalICMPTargets(), config)
}

// TelegramICMPTargets returns the existing Telegram DC registry in the
// structured ICMP format. The returned slice does not share mutable state with
// the legacy formatter.
func TelegramICMPTargets() []ICMPTarget {
	targets := make([]ICMPTarget, 0, len(model.TelegramDataCenters))
	for _, dc := range model.TelegramDataCenters {
		targets = append(targets, ICMPTarget{
			ID:        "telegram-dc-" + strconv.Itoa(dc.ID),
			Name:      dc.Name + " " + dc.Location,
			Host:      dc.IP,
			IPVersion: "ipv4",
		})
	}
	return targets
}

// IPv6TelegramICMPTargets uses the production DC addresses in Telegram Desktop.
func IPv6TelegramICMPTargets() []ICMPTarget {
	// https://github.com/telegramdesktop/tdesktop/blob/dev/Telegram/SourceFiles/mtproto/mtproto_dc_options.cpp
	addresses := map[int]string{
		1: "2001:b28:f23d:f001::a",
		2: "2001:67c:4e8:f002::a",
		3: "2001:b28:f23d:f003::a",
		4: "2001:67c:4e8:f004::a",
		5: "2001:b28:f23f:f005::a",
	}
	targets := make([]ICMPTarget, 0, len(addresses))
	for _, dc := range model.TelegramDataCenters {
		if address := addresses[dc.ID]; address != "" {
			targets = append(targets, ICMPTarget{
				ID:        "telegram-dc-" + strconv.Itoa(dc.ID),
				Name:      dc.Name + " " + dc.Location,
				Host:      address,
				IPVersion: "ipv6",
			})
		}
	}
	return targets
}

// RunTelegramICMPProbes performs the Telegram DC test through the pure Go,
// context-aware ICMP runner.
func RunTelegramICMPProbes(ctx context.Context, config ICMPProbeConfig) []ICMPResult {
	return RunICMPProbes(ctx, TelegramICMPTargets(), config)
}

// RunWebsiteTCPProbes performs the popular website latency test as bounded TCP
// handshakes, preserving DNS/refused/timeout classifications.
func RunWebsiteTCPProbes(ctx context.Context, config TCPProbeConfig) []TCPResult {
	return RunTCPProbes(ctx, model.WebsiteTCPTargets(), config)
}
