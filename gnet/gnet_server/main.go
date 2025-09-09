package main

import (
	"log"

	"github.com/panjf2000/gnet/v2"
)

func main() {
	ProcessPacketRegister()
	chat := &NetServer{
		sessions: make(map[gnet.Conn]struct{}),
	}
	log.Fatal(gnet.Run(chat, "tcp://:9000", gnet.WithMulticore(true)))
}
