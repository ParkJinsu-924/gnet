package protocols

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/panjf2000/gnet/v2"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"

	any1 "github.com/golang/protobuf/ptypes/any"
)

func SendPacket(c gnet.Conn, packet proto.Message) error {
	anyPacket, err := anypb.New(packet)
	if err != nil {
		return err
	}

	pkt := &Packet{
		AnyMessage: anyPacket,
	}

	data, err := proto.Marshal(pkt)
	if err != nil {
		return err
	}

	buffer := bytes.NewBuffer(nil)

	// 데이터 길이를 4바이트 big endian으로 변환해 작성
	length := uint32(len(data))
	err = binary.Write(buffer, binary.BigEndian, length)
	if err != nil {
		return err
	}

	// 실제 데이터 쓰기
	_, err = buffer.Write(data)
	if err != nil {
		return err
	}

	// 네트워크에 전송 (단일 Write)
	_, err = c.Write(buffer.Bytes())
	if err != nil {
		return err
	}

	return nil
}

func ParsePacket(c gnet.Conn) (pkt *any1.Any, result bool) {
	pkt = nil
	result = false

	headerSize := 4
	// 1. 먼저 4바이트 peek로 길이 읽기
	headerBytes, err := c.Peek(4)
	if err != nil {
		fmt.Println("peek length header error:", err)
		return
	}

	packetLen := int(binary.BigEndian.Uint32(headerBytes))
	if packetLen <= 0 {
		fmt.Println("invalid packet length:", packetLen)
		c.Discard(headerSize)
		return
	}

	// 2. 전체 패킷 길이 (4바이트 길이 헤더 + 실제 메시지)
	totalLen := headerSize + packetLen

	// 3. 전체 패킷이 도착했는지 체크
	buf, err := c.Peek(totalLen)
	if err != nil {
		// 아직 전체 데이터가 도착하지 않음
		return
	}

	// 4. 4바이트 길이 헤더 버리기
	c.Discard(headerSize)

	// 5. 나머지 데이터 Unmarshal
	packetData := buf[headerSize:totalLen]
	packet := &Packet{}
	if err := proto.Unmarshal(packetData, packet); err != nil {
		fmt.Println("proto unmarshal err:", err)
		// 이 패킷의 남은 바이트 버리기
		c.Discard(packetLen)
		return
	}

	pkt = packet.GetAnyMessage()
	if pkt == nil {
		fmt.Println("empty any message")
		c.Discard(packetLen)
		return
	}

	result = true

	// 6. 데이터 버리기
	c.Discard(packetLen)

	return
}
