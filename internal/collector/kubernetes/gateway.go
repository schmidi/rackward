package kubernetes

import (
	"cmp"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/Bestbow35/rackward/internal/collector"
	"github.com/Bestbow35/rackward/internal/model"
)

// The Gateway API (decision 0185): an HTTPRoute hangs on the listeners of a Gateway and leads its names to services.

// listeners are the listeners of g a route hangs on by ref.
func listeners(g *Gateway, ref ParentRef) []Listener {
	var out []Listener
	for _, l := range g.Spec.Listeners {
		if (ref.SectionName == "" || ref.SectionName == l.Name) && (ref.Port == 0 || ref.Port == l.Port) {
			out = append(out, l)
		}
	}
	return out
}

// attachment is what the Gateways say of a route: the names it answers, those served over HTTPS, and where.
type attachment struct {
	hosts []string
	tls   map[string]bool
	at    map[string][]string // name → the Gateways' addresses
}

// attach follows a route to its Gateways. A route that hangs on none (a service mesh's, or one every Gateway refused) answers
// no name from outside.
func attach(r *HTTPRoute, gateways map[string]*Gateway) attachment {
	a := attachment{tls: map[string]bool{}, at: map[string][]string{}}
	for _, ref := range r.Spec.ParentRefs {
		if ref.Kind != "" && ref.Kind != "Gateway" || refused(r, ref) {
			continue
		}
		var on []Listener
		var ips []string
		if g := gateways[cmp.Or(ref.Namespace, r.Metadata.Namespace)+"/"+ref.Name]; g != nil {
			on, ips = listeners(g, ref), addresses(g)
		}
		names := r.Spec.Hostnames
		if len(names) == 0 { // then the listeners' names are the route's
			for _, l := range on {
				names = append(names, l.Hostname)
			}
		}
		for _, h := range names {
			h = strings.ToLower(strings.TrimSpace(h))
			if h == "" {
				continue
			}
			if !slices.Contains(a.hosts, h) {
				a.hosts = append(a.hosts, h)
			}
			for _, l := range on {
				if strings.EqualFold(l.Protocol, "HTTPS") && covers(l.Hostname, h) {
					a.tls[h] = true
				}
			}
			for _, ip := range ips {
				if !slices.Contains(a.at[h], ip) {
					a.at[h] = append(a.at[h], ip)
				}
			}
		}
	}
	return a
}

// covers: a listener for this name (or, "*.", for names under it; none, for every name) takes host.
func covers(listener, host string) bool {
	l := strings.ToLower(listener)
	if rest, ok := strings.CutPrefix(l, "*"); ok {
		return strings.HasSuffix(host, rest)
	}
	return l == "" || l == host
}

// refused: the Gateway said it doesn't take the route.
func refused(r *HTTPRoute, ref ParentRef) bool {
	for _, p := range r.Status.Parents {
		if p.ParentRef.Name != ref.Name || cmp.Or(p.ParentRef.Namespace, r.Metadata.Namespace) != cmp.Or(ref.Namespace, r.Metadata.Namespace) ||
			p.ParentRef.SectionName != ref.SectionName {
			continue
		}
		for _, c := range p.Conditions {
			if c.Type == "Accepted" && c.Status == "False" {
				return true
			}
		}
	}
	return false
}

func addresses(g *Gateway) []string {
	var out []string
	for _, x := range g.Status.Addresses {
		if a, err := netip.ParseAddr(strings.TrimSpace(x.Value)); err == nil {
			out = append(out, a.Unmap().String())
		}
	}
	return out
}

func gatewaysByName(gateways []Gateway) map[string]*Gateway {
	out := map[string]*Gateway{}
	for i := range gateways {
		out[gateways[i].Metadata.Namespace+"/"+gateways[i].Metadata.Name] = &gateways[i]
	}
	return out
}

// gatewayAddresses says where each name of an HTTPRoute is answered.
func gatewayAddresses(raw collector.Raw) (map[string][]string, error) {
	var gateways GatewayList
	if err := unmarshal(raw, FileGateways, &gateways, false); err != nil {
		return nil, err
	}
	var routes HTTPRouteList
	if err := unmarshal(raw, FileHTTPRoutes, &routes, false); err != nil {
		return nil, err
	}
	all, out := gatewaysByName(gateways.Items), map[string][]string{}
	for i := range routes.Items {
		for h, ips := range attach(&routes.Items[i], all).at {
			out[h] = ips
		}
	}
	return out, nil
}

// httpRoute are the routes of an HTTPRoute; its links are added.
func (l *linker) httpRoute(source, entry string, r *HTTPRoute, gateways map[string]*Gateway) []model.Route {
	ns := r.Metadata.Namespace
	a := attach(r, gateways)
	var out []model.Route
	seen := map[string]bool{}
	for _, host := range a.hosts {
		for _, rule := range r.Spec.Rules {
			paths := []string{""}
			if len(rule.Matches) > 0 {
				paths = paths[:0]
				for _, m := range rule.Matches {
					path := ""
					if m.Path != nil {
						path = strings.TrimSuffix(m.Path.Value, "/")
					}
					paths = append(paths, path)
				}
			}
			for _, b := range rule.BackendRefs { // none: a redirect
				if b.Kind != "" && b.Kind != "Service" || b.Group != "" || b.Name == "" || b.Weight != nil && *b.Weight == 0 {
					continue
				}
				in := cmp.Or(b.Namespace, ns)
				backend := b.Name + "." + in + ".svc"
				if b.Port > 0 {
					backend += ":" + strconv.Itoa(b.Port)
				}
				for _, path := range paths {
					if key := host + "|" + path + "|" + backend; !seen[key] {
						seen[key] = true
						out = append(out, model.Route{DeviceKey: entry, Proxy: Kind, Name: ns + "/" + r.Metadata.Name, Host: host,
							Path: path, Backend: backend, TLS: a.tls[host], Enabled: true, Source: source})
					}
				}
				for _, to := range l.ws.behind(l.svcs, in, b.Name) {
					l.add(model.ClusterLink{Host: host, To: to, Via: model.ViaIngress, TLS: a.tls[host], Service: b.Name})
				}
			}
		}
	}
	return out
}
