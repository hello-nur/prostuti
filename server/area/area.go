// Package area tells roughly where in Bangladesh an internet address is used: the district, or only the division when the
// town could be in several. The address itself is never kept. Mobile internet often leaves the network in Dhaka, so a
// student elsewhere can look as if they were there.
//
// The list is made by scripts/area_ranges.py from DB-IP's free city list of June 2026 (CC BY 4.0), which asks every page
// that shows a result to link to https://db-ip.com.
package area

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"net/netip"
	"sort"
	"strings"
	"sync"
)

//go:embed ranges.csv.gz
var packed []byte

type span struct {
	first, last netip.Addr
	place       string
}

var spans = sync.OnceValue(func() []span {
	unzipped, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		panic(fmt.Errorf("read area list: %w", err))
	}
	var list []span
	lines := bufio.NewScanner(unzipped)
	for lines.Scan() {
		parts := strings.SplitN(lines.Text(), ",", 3)
		place := parts[2]
		if division, ok := strings.CutPrefix(place, "~"); ok {
			place = division + " division"
		}
		list = append(list, span{netip.MustParseAddr(parts[0]), netip.MustParseAddr(parts[1]), place})
	}
	if err := lines.Err(); err != nil {
		panic(fmt.Errorf("read area list: %w", err))
	}

	return list
})

// Of is the district, or the division, an address is used in: "Sylhet" or "Khulna division". It is empty for an address
// outside Bangladesh or one the list does not have.
func Of(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ""
	}
	addr = addr.Unmap()
	list := spans()
	i := sort.Search(len(list), func(i int) bool { return list[i].last.Compare(addr) >= 0 })
	if i == len(list) || list[i].first.Compare(addr) > 0 {
		return ""
	}

	return list[i].place
}
