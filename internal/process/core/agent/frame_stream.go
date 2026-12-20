package agent

import (
	"errors"
	"io"
	"net"
)

func (a *Agent) InitFrameStream(mtu int, writeProcessFn func(frame []byte)) <-chan []byte {
	readCh := make(chan []byte)

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		defer close(readCh)

		for {
			buf := make([]byte, mtu+FrameAdditionalSize)
			n, err := a.udpConn.Read(buf)
			if err != nil {
				if errors.Is(err, io.EOF) {
					a.setCloseReason("разрыв UDP соединения")
					return
				}

				if errors.Is(err, net.ErrClosed) {
					a.setCloseReason("закрытие UDP соединения")
					return
				}

				continue
			}

			select {
			case readCh <- buf[:n]:
			case <-a.done:
				return
			}
		}

	}()

	a.udpWriteChan = make(chan []byte, StreamBufferCapacity)

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		for {
			select {
			case frame, ok := <-a.udpWriteChan:
				if !ok {
					return
				}

				if _, err := a.udpConn.WriteToUDPAddrPort(frame, a.udpAddr); err != nil {
					if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
						return
					}

					continue
				}

				writeProcessFn(frame)
			case <-a.done:
				return
			}
		}
	}()

	a.udpStreamUp.Store(true)
	return readCh
}

// отправляет кадр по UDP агенту
func (a *Agent) WriteEthernetFrame(frame []byte) {
	if !a.udpStreamUp.Load() {
		return
	}

	select {
	case <-a.done:
		return
	default:
	}

	select {
	case a.udpWriteChan <- frame:
	default:
	}
}
