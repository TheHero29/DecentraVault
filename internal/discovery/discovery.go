package discovery

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	BroadcastPort = 9999
	MagicPrefix   = "DVAULT:"
	AnnounceEvery = 3 * time.Second
	PeerTimeout   = 10 * time.Second
)

// Peer represents a discovered node on the LAN
type Peer struct {
	Addr     string // e.g. "http://192.168.1.5:8080"
	LastSeen time.Time
}

// Registry keeps track of discovered peers
type Registry struct {
	mu    sync.RWMutex
	peers map[string]*Peer
}

// NewRegistry creates a new peer registry
func NewRegistry() *Registry {
	return &Registry{
		peers: make(map[string]*Peer),
	}
}

// Add registers or refreshes a peer
func (r *Registry) Add(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.peers[addr] = &Peer{Addr: addr, LastSeen: time.Now()}
}

// LivePeers returns all peers seen within PeerTimeout
func (r *Registry) LivePeers() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cutoff := time.Now().Add(-PeerTimeout)
	var result []string
	for _, p := range r.peers {
		if p.LastSeen.After(cutoff) {
			result = append(result, p.Addr)
		}
	}
	return result
}

// StartAnnouncer broadcasts this node's presence on the LAN via UDP
func StartAnnouncer(nodePort string) {
	// Get the machine's LAN IP
	lanIP := getLANIP()
	msg := fmt.Sprintf("%shttp://%s:%s", MagicPrefix, lanIP, nodePort)

	go func() {
		for {
			broadcast(msg)
			time.Sleep(AnnounceEvery)
		}
	}()

	fmt.Printf("LAN discovery: announcing as http://%s:%s on UDP :%d\n", lanIP, nodePort, BroadcastPort)
}

// StartListener listens for UDP broadcast announcements and adds peers to the registry
func StartListener(reg *Registry) {
	go func() {
		addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", BroadcastPort))
		if err != nil {
			fmt.Printf("Discovery listener error: %v\n", err)
			return
		}

		conn, err := net.ListenUDP("udp", addr)
		if err != nil {
			fmt.Printf("Discovery listener error: %v\n", err)
			return
		}
		defer conn.Close()

		buf := make([]byte, 256)
		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				continue
			}
			msg := string(buf[:n])
			if strings.HasPrefix(msg, MagicPrefix) {
				peerAddr := strings.TrimPrefix(msg, MagicPrefix)
				reg.Add(peerAddr)
			}
		}
	}()

	fmt.Printf("LAN discovery: listening for peers on UDP :%d\n", BroadcastPort)
}

// broadcast sends a UDP broadcast packet to the LAN
func broadcast(msg string) {
	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{
		IP:   net.IPv4bcast,
		Port: BroadcastPort,
	})
	if err != nil {
		return
	}
	defer conn.Close()
	conn.Write([]byte(msg))
}

// getLANIP returns the first non-loopback IPv4 address
func getLANIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}
	return "127.0.0.1"
}
