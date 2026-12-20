package agent

import (
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"time"
)

func (a *Agent) AcceptLink(mtu int, linkKey string) error {
	// устанавливаем дедлайн ожидания запроса
	if err := a.tcpConn.SetReadDeadline(time.Now().Add(TCPReadTimeout)); err != nil {
		return fmt.Errorf("ошибка при установке дедлайна чтения TCP сообщения: %w", err)
	}

	// ожидаем приход запроса на сопряжение
	var linkRequest LinkAgentRequest
	if err := a.tcpDecoder.Decode(&linkRequest); err != nil {
		return fmt.Errorf("ошибка чтения запроса на сопряжение: %w", err)
	}

	if len(linkRequest.MAC) != 6 {
		return fmt.Errorf("в запросе MAC неверной длинны: %d", len(linkRequest.MAC))
	}

	// сбрасываем дедлайн
	if err := a.tcpConn.SetReadDeadline(time.Time{}); err != nil {
		return fmt.Errorf("ошибка при сбросе дедлайна чтения TCP сообщения: %w", err)
	}

	a.MAC = [6]byte(linkRequest.MAC)

	// создаем udp прослушивание
	udpConn, err := net.ListenUDP("udp4", &net.UDPAddr{
		Port: 0,
	})
	if err != nil {
		return fmt.Errorf("ошибка открытия UDP прослушивания: %w", err)
	}

	// собираем инструкцию
	instructions := Instructions{
		UDPPort:   strconv.Itoa(udpConn.LocalAddr().(*net.UDPAddr).Port),
		VirtualIP: a.virtualSubnet.String(),
		MTU:       mtu,
		LinkKey:   linkKey,
	}

	// отвечаем на запрос сопряжения инструкциями, которые должен применить агент
	if err := a.tcpConn.SetWriteDeadline(time.Now().Add(TCPWriteTimeout)); err != nil {
		return fmt.Errorf("ошибка установки дедлайна отправки TCP сообщения: %w", err)
	}

	if err := a.tcpEncoder.Encode(instructions); err != nil {
		return fmt.Errorf("ошибка отправки инструкции через TCP: %w", err)
	}

	if err := a.tcpConn.SetWriteDeadline(time.Time{}); err != nil {
		return fmt.Errorf("ошибка сброса дедлайна отправки TCP сообщения: %w", err)
	}

	a.udpConn = udpConn

	return nil
}

func (a *Agent) WaitTestUDPDatagram(mtu int, linkKey string) error {
	if err := a.udpConn.SetReadDeadline(time.Now().Add(UDPReadTimeout)); err != nil {
		return fmt.Errorf("ошибка установки дедлайна чтения UDP сообщения: %w", err)
	}

	buf := make([]byte, mtu+FrameAdditionalSize)
	bytes, from, err := a.udpConn.ReadFromUDPAddrPort(buf)
	if err != nil {
		return fmt.Errorf("ошибка чтения UDP датаграммы: %w", err)
	}

	a.udpAddr = from

	if err := a.udpConn.SetReadDeadline(time.Time{}); err != nil {
		return fmt.Errorf("ошибка при сбросе дедлайна чтения UDP сообщения: %w", err)
	}

	frame := buf[:bytes]
	var testUDPDatagram UDPTestDatagram

	if err := json.Unmarshal(frame, &testUDPDatagram); err != nil {
		return fmt.Errorf("ошибка десериализации тестовой UDP датаграммы: %w", err)
	}

	if testUDPDatagram.LinkKey != linkKey {
		return fmt.Errorf("ключ сопряжения не соответствует отправленному:\nполучено=%s\nотправлено=%s\n", testUDPDatagram.LinkKey, linkKey)
	}

	if err := a.tcpConn.SetWriteDeadline(time.Now().Add(TCPWriteTimeout)); err != nil {
		return fmt.Errorf("ошибка при сбросе дедлайна чтения UDP сообщения: %w", err)
	}

	return nil
}

func (a *Agent) ConfirmLink(linkKey string) error {
	if err := a.tcpConn.SetWriteDeadline(time.Now().Add(TCPWriteTimeout)); err != nil {
		return fmt.Errorf("ошибка установки дедлайна отправки TCP сообщения: %w", err)
	}

	linkConfirm := LinkConfirm{
		LinkKey: linkKey,
	}

	if err := a.tcpEncoder.Encode(linkConfirm); err != nil {
		return fmt.Errorf("ошибка при отправке подтверждения сопряжения по TCP: %w", err)
	}

	if err := a.tcpConn.SetWriteDeadline(time.Time{}); err != nil {
		return fmt.Errorf("ошибка при сбросе дедлайна чтения TCP сообщения: %w", err)
	}

	return nil
}
