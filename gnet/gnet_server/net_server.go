package main

import (
	"fmt"
	"protocols"
	"strings"
	"sync"

	"github.com/panjf2000/gnet/v2"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type NetServer struct {
	gnet.BuiltinEventEngine
	sessions map[gnet.Conn]struct{}
	mu       sync.RWMutex
}

func (cs *NetServer) OnOpen(c gnet.Conn) (out []byte, action gnet.Action) {
	cs.mu.Lock()
	cs.sessions[c] = struct{}{}
	cs.mu.Unlock()

	fmt.Println("connected")

	return
}

func (cs *NetServer) OnClose(c gnet.Conn, err error) (action gnet.Action) {
	cs.mu.Lock()
	delete(cs.sessions, c)
	cs.mu.Unlock()

	return
}

func (cs *NetServer) OnTraffic(c gnet.Conn) gnet.Action {
	packet, result := protocols.ParsePacket(c)
	if result == false {
		fmt.Println("OnTraffic Error")
		return gnet.None
	}

	// Derive protobuf full name from Any.TypeUrl: scheme 'type.googleapis.com/<full_name>'
	typeURL := packet.GetTypeUrl()
	fullName := typeURL
	if idx := strings.LastIndex(typeURL, "/"); idx >= 0 && idx+1 < len(typeURL) {
		fullName = typeURL[idx+1:]
	}

	{ //
		if handler, ok := handlerMap[protoreflect.FullName(fullName)]; ok {
			handler(c, packet)
		} else {
			fmt.Println("no handler for type:", typeURL)
		}
	}

	return gnet.None
}
