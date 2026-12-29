package config

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Front is how the lab's front door listens, and with which certificate.
type Front struct {
	Listen string `json:"listen"`
	// PublicPort is the port in the addresses that students open. Behind a proxy
	// or a port forward that is not the one in Listen.
	PublicPort int `json:"public_port"`
	// Certificate and Key are PEM files for all of the lab's names. Without
	// them the front door signs its own, with an authority it keeps in DataDir.
	Certificate string `json:"certificate"`
	Key         string `json:"key"`
	DataDir     string `json:"data_dir"`
	StudentPort int    `json:"student_port"` // where `student` listens
}

// Site is a website of the lab that students reach through the front door.
type Site struct {
	Host     string `json:"host"`     // its public name
	Upstream string `json:"upstream"` // http(s)://address[:port] on the lab network
}

var (
	siteKey    = regexp.MustCompile(`^(?:[A-Za-z0-9][A-Za-z0-9.-]*:)?[0-9]{1,5}$`)
	publicName = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?$`)
)

// Origin is how a browser gets to one of the lab's names: https://name, and the
// port when it is not the usual one.
func (c *Config) Origin(name string) string {
	if c.Front.PublicPort == 0 || c.Front.PublicPort == 443 {
		return "https://" + name
	}
	return "https://" + name + ":" + strconv.Itoa(c.Front.PublicPort)
}

// UpstreamURL is the parsed upstream.
func (s Site) UpstreamURL() (*url.URL, error) {
	u, err := url.Parse(s.Upstream)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		strings.TrimSuffix(s.Upstream, "/") != u.Scheme+"://"+u.Host {
		return nil, fmt.Errorf("upstream: %q is not http(s)://address[:port]", s.Upstream)
	}
	return u, nil
}

func (c *Config) validateSites() error {
	switch {
	case c.PublicName == "" && (c.AuthFile != "" || len(c.Sites) > 0):
		return errors.New("auth_file and sites need public_name")
	case c.PublicName != "" && !publicName.MatchString(c.PublicName):
		return fmt.Errorf("public_name: %q is not a host name in small letters", c.PublicName)
	case (c.Front.Certificate == "") != (c.Front.Key == ""):
		return errors.New("front: certificate and key go together")
	case c.Front.PublicPort < 1 || c.Front.PublicPort > 65535:
		return fmt.Errorf("front: public_port: %d is not a port", c.Front.PublicPort)
	}
	upstreams := map[string]string{}
	for key, s := range c.Sites {
		_, err := s.UpstreamURL()
		other, twice := upstreams[s.Host]
		switch {
		case err != nil:
		case !siteKey.MatchString(key):
			err = errors.New("the name is <port>, <machine>:<port> or <site>.<machine>:<port>")
		case !publicName.MatchString(s.Host):
			err = fmt.Errorf("host: %q is not a host name in small letters", s.Host)
		case s.Host == c.PublicName:
			err = errors.New("host: this is the player's own name")
		case twice && other != s.Upstream:
			err = fmt.Errorf("host: %s already leads to %s", s.Host, other)
		}
		if err != nil {
			return fmt.Errorf("sites: %s: %w", key, err)
		}
		upstreams[s.Host] = s.Upstream
	}
	return nil
}

// Probe is the address that tells whether a tab's page is up, "" for none, and
// the name to ask it for: one address may have many sites, as a cluster's ingress
// does, and answers for a name it does not know whether they are up or not.
func (c *Config) Probe(key string) (address, host string) {
	if address, set := c.Probes[key]; set {
		return address, ""
	}
	return c.Sites[key].Upstream, c.Sites[key].Host
}
