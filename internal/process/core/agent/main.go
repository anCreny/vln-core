package agent

import (
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
)

type Agent struct {

	// network
	tcpConn net.Conn
	udpConn *net.UDPConn

	tcpDecoder *json.Decoder
	tcpEncoder *json.Encoder

	udpAddr netip.AddrPort

	// core sugar
	MAC [6]byte

	virtualSubnet   netip.Prefix
	releaseSubnetFn func()

	// frame stream
	udpWriteChan chan []byte
	udpStreamUp  atomic.Bool

	// command stream
	tcpWriteChan chan Command
	tcpStreamUp  atomic.Bool

	// commands
	commandGets map[commandType]map[string]chan any
	commandsMu  sync.RWMutex

	// close reason
	closeReason  string
	reasonMu     sync.RWMutex
	setCloseOnce sync.Once

	// close
	done      chan struct{}
	wg        sync.WaitGroup
	closeOnce sync.Once
}

func New(tcpConn net.Conn, virtualSubnet netip.Prefix, releaseVirtualSubnetFn func()) *Agent {
	return &Agent{
		tcpConn:         tcpConn,
		tcpEncoder:      json.NewEncoder(tcpConn),
		tcpDecoder:      json.NewDecoder(tcpConn),
		virtualSubnet:   virtualSubnet,
		done:            make(chan struct{}),
		commandGets:     make(map[commandType]map[string]chan any),
		releaseSubnetFn: releaseVirtualSubnetFn,
	}
}

func (a *Agent) Close(reason string) {
	a.setCloseReason(fmt.Sprintf("ядро инициализировало прекращение работы с агентом: %s", reason))

	if a.tcpConn != nil {
		a.tcpConn.Close()
	}

	if a.udpConn != nil {
		a.udpConn.Close()
	}

	a.closeOnce.Do(func() {
		close(a.done)
		a.releaseSubnetFn()
	})

	a.wg.Wait()
}

func (a *Agent) Done() <-chan struct{} {
	return a.done
}

func (a *Agent) setCloseReason(reason string) {
	a.setCloseOnce.Do(func() {
		a.reasonMu.Lock()
		a.closeReason = reason
		a.reasonMu.Unlock()
	})
}

func (a *Agent) CloseReason() string {
	a.reasonMu.RLock()
	defer a.reasonMu.RUnlock()
	return a.closeReason
}
