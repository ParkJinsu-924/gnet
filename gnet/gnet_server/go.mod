module gnet_server

go 1.24

require github.com/panjf2000/gnet/v2 v2.9.3

require (
	github.com/smallnest/ringbuffer v0.0.0-20250317021400-0da97b586904
	google.golang.org/protobuf v1.36.8
	protocols v0.0.0
)

replace protocols => ../protocols

require (
	github.com/golang/protobuf v1.5.0 // indirect
	github.com/panjf2000/ants/v2 v2.11.3 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.27.0 // indirect
	golang.org/x/sync v0.11.0 // indirect
	golang.org/x/sys v0.30.0 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.2.1 // indirect
)
