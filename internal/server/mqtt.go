package server

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

// mqttConn: عميل MQTT صغير (3.1.1) على TCP عادي، من غير أي مكتبة برة.
// الوسيط بيشوف حروف مش مفهومة بس، زي الأول.
type mqttConn struct {
	conn net.Conn
	rd   *bufio.Reader
	wmu  sync.Mutex
	stop chan struct{}
	once sync.Once
}

var mqttBrokers = []string{
	"broker.emqx.io:1883",
	"test.mosquitto.org:1883",
	"broker.hivemq.com:1883",
}

func mqttDial(broker, clientID string) (*mqttConn, error) {
	c, err := net.DialTimeout("tcp", broker, 8*time.Second)
	if err != nil {
		return nil, err
	}
	m := &mqttConn{conn: c, rd: bufio.NewReaderSize(c, 32*1024), stop: make(chan struct{})}
	if err := m.connect(clientID); err != nil {
		c.Close()
		return nil, err
	}
	return m, nil
}

func (m *mqttConn) connect(clientID string) error {
	var body []byte
	body = appendStr(body, "MQTT")
	body = append(body, 4)    // level 3.1.1
	body = append(body, 0x02) // clean session
	body = append(body, 0, 60)
	body = appendStr(body, clientID)
	if err := m.write(0x10, body); err != nil {
		return err
	}
	m.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	hdr, payload, err := m.readPacket()
	if err != nil {
		return err
	}
	m.conn.SetReadDeadline(time.Time{})
	if hdr != 0x20 || len(payload) < 2 {
		return errors.New("mqtt: bad connack")
	}
	if payload[1] != 0 {
		return fmt.Errorf("mqtt: refused %d", payload[1])
	}
	return nil
}

func (m *mqttConn) Subscribe(topic string) error {
	var body []byte
	body = append(body, 0, 1) // packet id
	body = appendStr(body, topic)
	body = append(body, 0) // QoS 0
	return m.write(0x82, body)
}

func (m *mqttConn) Publish(topic string, payload []byte) error {
	var body []byte
	body = appendStr(body, topic)
	body = append(body, payload...)
	return m.write(0x30, body)
}

func (m *mqttConn) Ping() error { return m.write(0xC0, nil) }

func (m *mqttConn) write(first byte, body []byte) error {
	buf := make([]byte, 0, len(body)+5)
	buf = append(buf, first)
	buf = appendVarint(buf, len(body))
	buf = append(buf, body...)
	m.wmu.Lock()
	defer m.wmu.Unlock()
	m.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := m.conn.Write(buf)
	return err
}

// ReadLoop: بيقرأ لحد ما الاتصال يقع، وبيرجّع الرسايل اللي جاية.
func (m *mqttConn) ReadLoop(onMsg func([]byte)) error {
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	go func() {
		for {
			select {
			case <-m.stop:
				return
			case <-ping.C:
				m.Ping()
			}
		}
	}()
	for {
		hdr, payload, err := m.readPacket()
		if err != nil {
			return err
		}
		switch hdr >> 4 {
		case 3: // PUBLISH
			if len(payload) < 2 {
				continue
			}
			n := int(binary.BigEndian.Uint16(payload[:2]))
			if len(payload) < 2+n {
				continue
			}
			onMsg(payload[2+n:])
		}
	}
}

func (m *mqttConn) readPacket() (byte, []byte, error) {
	first, err := m.rd.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	mult, val := 1, 0
	for i := 0; i < 4; i++ {
		b, err := m.rd.ReadByte()
		if err != nil {
			return 0, nil, err
		}
		val += int(b&0x7F) * mult
		if b&0x80 == 0 {
			break
		}
		mult *= 128
	}
	if val < 0 || val > 4*1024*1024 {
		return 0, nil, errors.New("mqtt: packet too big")
	}
	buf := make([]byte, val)
	if _, err := io.ReadFull(m.rd, buf); err != nil {
		return 0, nil, err
	}
	return first, buf, nil
}

func (m *mqttConn) Close() {
	m.once.Do(func() { close(m.stop) })
	m.conn.Close()
}

func appendStr(dst []byte, s string) []byte {
	dst = append(dst, byte(len(s)>>8), byte(len(s)))
	return append(dst, s...)
}

func appendVarint(dst []byte, n int) []byte {
	for {
		b := byte(n % 128)
		n /= 128
		if n > 0 {
			b |= 0x80
		}
		dst = append(dst, b)
		if n == 0 {
			return dst
		}
	}
}
