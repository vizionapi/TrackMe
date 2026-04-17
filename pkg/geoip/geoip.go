package geoip

import (
	"log"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/oschwald/geoip2-golang"
	"github.com/pagpeter/trackme/pkg/types"
)

var (
	cityDB *geoip2.Reader
	asnDB  *geoip2.Reader
	once   sync.Once
)

func dbPath(name string) string {
	if p := os.Getenv("GEOIP_DIR"); p != "" {
		return p + "/" + name
	}
	return "geoip-data/" + name
}

func initGeoIP() {
	once.Do(func() {
		var err error
		cityDB, err = geoip2.Open(dbPath("GeoLite2-City.mmdb"))
		if err != nil {
			log.Printf("geoip: City database unavailable (%v) — country/city fields will be empty", err)
			cityDB = nil
		}
		asnDB, err = geoip2.Open(dbPath("GeoLite2-ASN.mmdb"))
		if err != nil {
			log.Printf("geoip: ASN database unavailable (%v) — ASN fields will be empty", err)
			asnDB = nil
		}
	})
}

func cleanAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	addr = strings.Trim(addr, "[]")
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

// Lookup enriches the given remote address with GeoIP info.
// Accepts "host", "host:port", or "[v6]:port" forms.
func Lookup(remote string) types.GeoIPInfo {
	initGeoIP()
	host := cleanAddr(remote)
	info := types.GeoIPInfo{IP: host}
	ip := net.ParseIP(host)
	if ip == nil {
		return info
	}
	if cityDB != nil {
		if c, err := cityDB.City(ip); err == nil {
			info.Country = c.Country.Names["en"]
			info.CountryCode = c.Country.IsoCode
			info.City = c.City.Names["en"]
		}
	}
	if asnDB != nil {
		if a, err := asnDB.ASN(ip); err == nil {
			info.ASN = a.AutonomousSystemNumber
			info.ASNOrg = a.AutonomousSystemOrganization
		}
	}
	return info
}
