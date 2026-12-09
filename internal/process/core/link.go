package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/anCreny/vln-core/internal/process/events"

	"github.com/songgao/packets/ethernet"
)

func (c *Core) StartListenTCPConnect(port string) error {
	listener, err := net.Listen("tcp4", net.JoinHostPort("", port))
	if err != nil {
		return fmt.Errorf("ошибка создания слушателя tcp соединений: %w", err)
	}

	c.listener = listener

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					c.logger.Info("принятие tcp соединений завершено")
					return
				}
				c.logger.Warn("произошла ошибка при принятии tcp соединения", slog.String("error", err.Error()))
				continue
			}

			go c.processLink(conn)
		}
	}()

	return nil
}

func (c *Core) processLink(tcpConn net.Conn) {
	// принимаем запрос сопряжения

	decoder := json.NewDecoder(tcpConn)

	// дедлайн ожидания запроса
	if err := tcpConn.SetReadDeadline(time.Now().Add(TCPReadTimeout)); err != nil {
		c.logger.Warn("ошибка установки дедлайна чтения tcp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		return
	}

	var linkRequest LinkAgentRequest
	if err := decoder.Decode(&linkRequest); err != nil {
		c.logger.Warn("ошибка получения запроса на сопряжение от агента", slog.String("error", err.Error()))
		tcpConn.Close()
		return
	}

	if len(linkRequest.MAC) != 6 {
		c.logger.Warn("MAC пришедший в запросе сопряжения невалидный", slog.String("MAC", linkRequest.MAC.String()))
		tcpConn.Close()
		return
	}

	sourceMAC := [6]byte(linkRequest.MAC)

	// сбрасываем дедлайн
	if err := tcpConn.SetReadDeadline(time.Time{}); err != nil {
		c.logger.Warn("ошибка сброса дедлайна чтения tcp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		return
	}

	// создаем udp прослушивание
	udpConn, err := net.ListenUDP("udp4", &net.UDPAddr{
		Port: 0,
	})
	if err != nil {
		c.logger.Warn("ошибка открытия udp порта", slog.String("error", err.Error()))
		tcpConn.Close()
		return
	}

	virtualIP, ok := c.virtualNetwork.GetSubnet()
	if !ok {
		c.logger.Warn("нет свободных адресов в виртуальной сети")
		tcpConn.Close()
		return
	}

	// собираем инструкцию
	instructions := Instructions{
		UDPPort:   strconv.Itoa(udpConn.LocalAddr().(*net.UDPAddr).Port),
		VirtualIP: virtualIP.String(),
		MTU:       c.mtu,
		LinkKey:   c.linkKey.Generate(),
	}

	encoder := json.NewEncoder(tcpConn)

	// отвечаем на запрос сопряжения инструкциями, которые должен применить агент
	if err := tcpConn.SetWriteDeadline(time.Now().Add(TCPWriteTimeout)); err != nil {
		c.logger.Warn("ошибка установления дедлайна отправки пакета tcp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	if err := encoder.Encode(instructions); err != nil {
		c.logger.Warn("ошибка отправки иструкции агенту", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	if err := tcpConn.SetWriteDeadline(time.Time{}); err != nil {
		c.logger.Warn("ошибка сброса дедлайна отправки пакета tcp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	// после принятия инструкций (и их установления) агент должен отправить тестовую udp датаграмму, ждем...

	if err := udpConn.SetReadDeadline(time.Now().Add(UDPReadTimeout)); err != nil {
		c.logger.Warn("ошибка установления дедлайна чтения из udp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	buf := make([]byte, c.mtu+FrameAdditionalSize)
	bytes, from, err := udpConn.ReadFromUDPAddrPort(buf)
	if err != nil {
		c.logger.Warn("ошибка чтения тестовой udp датаграммы", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	if err := udpConn.SetReadDeadline(time.Time{}); err != nil {
		c.logger.Warn("ошибка сброса дедлайна для чтения из udp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	frame := buf[:bytes]
	var testUDPDatagram UDPTestDatagram

	if err := json.Unmarshal(frame, &testUDPDatagram); err != nil {
		c.logger.Warn("ошибка десериализации тестовой датаграммы", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	if testUDPDatagram.LinkKey != instructions.LinkKey {
		c.logger.Warn("link_key отправленный в инструкции не совпадает с ключем в тестовой датаграмме", slog.String("want", instructions.LinkKey), slog.String("have", testUDPDatagram.LinkKey))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	if err := tcpConn.SetWriteDeadline(time.Now().Add(TCPWriteTimeout)); err != nil {
		c.logger.Warn("ошибка установления дедлайна отправки пакета tcp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)
		return
	}

	// сначала регистрируем прослушивание и запись
	streamCh := make(chan ethernet.Frame, StreamBuffer)

	// заранее формируем события, которые будем отправлять
	agentConnectedEvent := events.Event{
		MAC: sourceMAC,
		Payload: events.AgentConnected{
			VirtualIP: virtualIP.Addr(),
		},
	}
	agentDisconnectedEvent := events.Event{
		MAC:     sourceMAC,
		Payload: events.AgentDisconnected{},
	}

	// запись
	c.agentsWg.Add(1)
	go func() {
		defer c.agentsWg.Done()
		for {
			frame, ok := <-streamCh
			if !ok {
				// канал закрыт, нужно закрыть и соединение
				if err := udpConn.Close(); err != nil {
					c.logger.Warn("во время закрытия udp соединения произошла ошибка", slog.Any("agent_mac", sourceMAC), slog.String("error", err.Error()))
				}

				if err := tcpConn.Close(); err != nil {
					c.logger.Warn("во время закрытия tcp соединения произошла ошибка", slog.Any("agent_mac", sourceMAC), slog.String("error", err.Error()))
				}

				return
			}

			_, err := udpConn.WriteToUDPAddrPort(frame, from)
			if err != nil {
				c.logger.Warn("ошибка записи кадра в udp соединение", slog.Any("agent_mac", sourceMAC), slog.String("error", err.Error()))
				continue
			}

			// регистрируем событие, что агент получит кадр
			c.eventWriter.WriteEventWithoutLost(events.Event{
				MAC: sourceMAC,
				Payload: events.AgentOutcomeFrame{
					Frame: frame,
				},
			})
		}
	}()

	// чтение
	c.agentsWg.Add(1)
	go func() {
		defer c.agentsWg.Done()
		defer c.virtualNetwork.ReleaseSubnet(virtualIP)
		defer c.eventWriter.WriteEventWithLost(agentDisconnectedEvent)
		for {
			buf := make([]byte, c.mtu+FrameAdditionalSize)
			bytes, err := udpConn.Read(buf)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				c.logger.Warn("ошибка чтения кадра из udp соединения", slog.Any("agent_mac", sourceMAC), slog.String("error", err.Error()))
				continue
			}

			frame := buf[:bytes]

			// регистрируем событие, что от агента пришел кадр
			c.eventWriter.WriteEventWithLost(events.Event{
				MAC: sourceMAC,
				Payload: events.AgentIncomeFrame{
					Frame: frame,
				},
			})

			c.ForwardFrame(sourceMAC, frame)
		}
	}()

	// потом отправляем подтверждение сопряжения

	// регистрируем нового агента в сети
	c.agentsMu.Lock()
	agentCh, ok := c.agents[sourceMAC]
	if ok {
		close(agentCh)
	}

	c.agents[sourceMAC] = streamCh
	c.agentsMu.Unlock()

	linkConfirm := LinkConfirm{
		LinkKey: instructions.LinkKey,
	}

	if err := encoder.Encode(linkConfirm); err != nil {
		c.logger.Warn("ошибка отправки подтверждения сопряжения", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)

		// снимаем регистрацию
		c.agentsMu.Lock()
		if current, ok := c.agents[sourceMAC]; ok && current == streamCh {
			delete(c.agents, sourceMAC)
		}
		close(streamCh)
		c.agentsMu.Unlock()
		return
	}

	if err := tcpConn.SetWriteDeadline(time.Time{}); err != nil {
		c.logger.Warn("ошибка сброса дедлайна отправки пакета tcp соединения", slog.String("error", err.Error()))
		tcpConn.Close()
		udpConn.Close()
		c.virtualNetwork.ReleaseSubnet(virtualIP)

		// снимаем регистрацию
		c.agentsMu.Lock()
		if current, ok := c.agents[sourceMAC]; ok && current == streamCh {
			delete(c.agents, sourceMAC)
		}
		close(streamCh)
		c.agentsMu.Unlock()
		return
	}

	c.logger.Info("агент подключен", slog.String("virtual_ip", instructions.VirtualIP))

	// регистрируем событие, что подключился новый агент
	c.eventWriter.WriteEventWithoutLost(agentConnectedEvent)

	c.agentsWg.Add(1)
	go func() {
		defer c.agentsWg.Done()
		for {
			buf := make([]byte, c.mtu+FrameAdditionalSize)
			bytes, err := tcpConn.Read(buf)
			if err != nil {
				if errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF) {
					c.agentsMu.Lock()
					if current, ok := c.agents[sourceMAC]; ok && current == streamCh {
						close(current)
						delete(c.agents, sourceMAC)
					}
					c.agentsMu.Unlock()

					c.logger.Info("агент отключен", slog.String("virtual_ip", virtualIP.String()))
					return
				}

				slog.Warn("произошла ошибка при чтении данных из tcp соединения", slog.Any("error", err))
				continue
			}

			pack := buf[:bytes]

			c.logger.Warn("пришел tcp пакет; общение по tcp пока не реализовано, обработан не будет.", slog.String("packet", string(pack)))
		}
	}()
}
