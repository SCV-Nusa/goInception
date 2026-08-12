// Copyright 2016 The etcd Authors
// Local helpers extracted so clientv3 can dial without the legacy
// clientv3/balancer package (incompatible with modern grpc-go APIs).

package clientv3

import (
	"context"
	"net"
	"net/url"
	"strings"
)

// parseEndpoint parses an endpoint of the form
// (http|https)://<host>*|(unix|unixs)://<path>)
// and returns a protocol ('tcp' or 'unix'),
// host (or filepath if a unix socket),
// scheme (http, https, unix, unixs).
func parseEndpoint(endpoint string) (proto string, host string, scheme string) {
	proto = "tcp"
	host = endpoint
	u, uerr := url.Parse(endpoint)
	if uerr != nil || !strings.Contains(endpoint, "://") {
		return proto, host, scheme
	}
	scheme = u.Scheme

	// strip scheme:// prefix since grpc dials by host
	host = u.Host
	switch u.Scheme {
	case "http", "https":
	case "unix", "unixs":
		proto = "unix"
		host = u.Host + u.Path
	default:
		proto, host = "", ""
	}
	return proto, host, scheme
}

// contextDialer dials an endpoint using net.Dialer.
func contextDialer(ctx context.Context, dialEp string) (net.Conn, error) {
	proto, host, _ := parseEndpoint(dialEp)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	dialer := &net.Dialer{}
	if deadline, ok := ctx.Deadline(); ok {
		dialer.Deadline = deadline
	}
	return dialer.DialContext(ctx, proto, host)
}
