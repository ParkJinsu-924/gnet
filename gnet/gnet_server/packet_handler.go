package main

import (
	"protocols"

	any1 "github.com/golang/protobuf/ptypes/any"
	"github.com/panjf2000/gnet/v2"
	"google.golang.org/protobuf/proto"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
)

type PacketHandler func(gnet.Conn, *any1.Any)

var handlerMap = make(map[protoreflect.FullName]PacketHandler)

//var handlerMap = make(map[string]PacketHandler)

func registerPacketHandler(msg proto.Message, handler PacketHandler) {

	//anyCr, err := anypb.New(msg)
	//if err != nil {
	//	panic(err)
	//}
	//anyCr.GetTypeUrl()

	// Use protobuf full message name as the key (stable, not tied to type URL format)
	fullName := msg.ProtoReflect().Descriptor().FullName()

	handlerMap[fullName] = handler
}

func ProcessPacketRegister() {
	registerPacketHandler(new(protocols.CreateRoom), CreateRoomHandler)
	registerPacketHandler(new(protocols.EnterRoom), EnterRoomHandler)
}

func CreateRoomHandler(c gnet.Conn, msg *any1.Any) {
	createRoom := &protocols.CreateRoom{}

	err := msg.UnmarshalTo(createRoom)
	if err != nil {
		panic(err)
	}

	createRoomResult := &protocols.ResultCreateRoom{
		Payload1: "Response",
	}

	protocols.SendPacket(c, createRoomResult)
}

func EnterRoomHandler(c gnet.Conn, msg *any1.Any) {
	enterRoom := &protocols.EnterRoom{}

	err := msg.UnmarshalTo(enterRoom)
	if err != nil {
		panic(err)
	}

	enterRoomResult := &protocols.ResultEnterRoom{
		Payload1: "Response",
	}

	protocols.SendPacket(c, enterRoomResult)
}
