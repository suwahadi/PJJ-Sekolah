package storage

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"

	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"

	"pjj/internal/platform/config"
)

var (
	ErrInsecureEndpoint = errors.New("storage: external endpoint must use https")
	ErrPrivateEndpoint  = errors.New("storage: external endpoint resolves to a non-public address")
	sharedAddressSpace  = netip.MustParsePrefix("100.64.0.0/10")
)

func publicAddress(addr netip.Addr) bool {
	addr = addr.Unmap()
	return addr.IsGlobalUnicast() && !addr.IsPrivate() && !addr.IsLoopback() &&
		!addr.IsLinkLocalUnicast() && !sharedAddressSpace.Contains(addr)
}

func ValidateExternalEndpoint(ctx context.Context, endpoint string) error {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" {
		return ErrInsecureEndpoint
	}
	host := parsed.Hostname()
	if addr, err := netip.ParseAddr(host); err == nil {
		if !publicAddress(addr) {
			return ErrPrivateEndpoint
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, config.ExternalEndpointTimeout)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return err
	}
	for _, addr := range addrs {
		if !publicAddress(addr) {
			return ErrPrivateEndpoint
		}
	}
	return nil
}

func refusePrivate(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	addr, err := netip.ParseAddr(host)
	if err != nil || !publicAddress(addr) {
		return ErrPrivateEndpoint
	}
	return nil
}

func publicOnlyClient() *awshttp.BuildableClient {
	dialer := &net.Dialer{Timeout: config.ExternalEndpointTimeout, Control: refusePrivate}
	return awshttp.NewBuildableClient().WithTransportOptions(func(transport *http.Transport) {
		transport.DialContext = dialer.DialContext
		transport.Proxy = nil
	})
}
