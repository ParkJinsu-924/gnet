package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"

	"protocols"

	"google.golang.org/protobuf/proto"

	"github.com/panjf2000/gnet/v2"
)

type NetClient struct {
	gnet.BuiltinEventEngine
}

func (nc *NetClient) OnTraffic(c gnet.Conn) gnet.Action {
	packet, result := protocols.ParsePacket(c)
	if result == false {
		fmt.Println("OnTraffic Error")
	}

	fmt.Println(packet)

	return gnet.None
}

var clientConn gnet.Conn

func Send(packet proto.Message) error {
	return protocols.SendPacket(clientConn, packet)
}

func main() {
	client, err := gnet.NewClient(&NetClient{},
		gnet.WithReadBufferCap(1024))

	if err != nil {
		log.Fatal(err)
	}

	if client == nil {
		log.Fatal("client is nil")
	}

	err = client.Start()
	if err != nil {
		log.Fatal(err)
	}

	defer client.Stop()

	conn, err := client.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		log.Fatal(err)
	}

	clientConn = conn

	inputScanner := bufio.NewScanner(os.Stdin)
	for inputScanner.Scan() {
		input := inputScanner.Text()

		inputVal, _ := strconv.Atoi(input)

		var msg proto.Message

		if inputVal == 0 {
			msg = &protocols.EnterRoom{
				Payload1: int32(inputVal),
				Payload2: 456,
				Payload3: int32(inputVal),
			}
		} else if inputVal == 1 {
			msg = &protocols.CreateRoom{
				Payload1: int32(inputVal),
				Payload2: int32(inputVal),
			}
		}
		Send(msg)
	}
}
