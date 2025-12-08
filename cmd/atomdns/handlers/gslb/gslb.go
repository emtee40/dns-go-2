package gslb

import (
	"context"

	"codeberg.org/miekg/dns"
)

type Gslb struct {
	// stuff
}

func (g *Gslb) HandlerFunc(_ dns.HandlerFunc) dns.HandlerFunc {
	return dns.HandlerFunc(func(ctx context.Context, w dns.ResponseWriter, r *dns.Msg) {
	})
}
