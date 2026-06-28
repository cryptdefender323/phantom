package handlers


import (

	"log"

	"time"

	rportfwd "github.com/cryptdefender3232/phantom/implant/phantom/rportfwd"
	"github.com/cryptdefender3232/phantom/implant/phantom/tcpproxy"
	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

var (
	genericRportFwdHandlers = map[uint32]TunnelHandler{
		pb.MsgRportFwdListenersReq:     rportFwdListenersHandler,
		pb.MsgRportFwdStartListenerReq: rportFwdStartListenerHandler,
		pb.MsgRportFwdStopListenerReq:  rportFwdStopListenerHandler,
	}
)

func GetRportFwdHandlers() map[uint32]TunnelHandler {
	return genericRportFwdHandlers
}

func rportFwdListenersHandler(envelope *pb.Envelope, connection *transports.Connection) {

	forwards := rportfwd.Portfwds.List()
	var portfwdListeners []*pb.RportFwdListener

	for _, portfwd := range forwards {

		portfwdListeners = append(portfwdListeners, &pb.RportFwdListener{
			ID:             uint32(portfwd.ID),
			BindAddress:    portfwd.BindAddr,
			ForwardAddress: portfwd.RemoteAddr,
		})
	}
	data, _ := proto.Marshal(&pb.RportFwdListeners{
		Listeners: portfwdListeners,
		Response:  &commonpb.Response{},
	})
	connection.Send <- &pb.Envelope{
		ID:   envelope.ID,
		Data: data,
	}

}
func rportFwdStartListenerHandler(envelope *pb.Envelope, connection *transports.Connection) {
	req := &pb.RportFwdStartListenerReq{}
	resp := &pb.RportFwdListener{Response: &commonpb.Response{}}
	err := proto.Unmarshal(envelope.Data, req)
	if err != nil {
		resp.Response.Err = err.Error()
		data, _ := proto.Marshal(resp)
		connection.Send <- &pb.Envelope{
			ID:   envelope.ID,
			Data: data,
		}
		return
	}
	rportfwds := rportfwd.Portfwds.List()

	for _, r := range rportfwds {
		if r.BindAddr == req.BindAddress {
			resp.Response.Err = "Already listening on " + r.BindAddr + "\n"
			data, _ := proto.Marshal(resp)
			connection.Send <- &pb.Envelope{
				ID:   envelope.ID,
				Data: data,
			}
			return
		}
	}
	tcpProxy := &tcpproxy.Proxy{}
	var keepAlivePeriod time.Duration
	if req.KeepAlive > 0 {
		keepAlivePeriod = time.Duration(req.KeepAlive) * time.Second
	} else if req.KeepAlive < 0 {
		keepAlivePeriod = -1 * time.Second
	} else {
		keepAlivePeriod = 30 * time.Second
	}

	channelProxy := &rportfwd.ChannelProxy{
		Conn:            connection,
		RemoteAddr:      req.ForwardAddress,
		BindAddr:        req.BindAddress,
		KeepAlivePeriod: keepAlivePeriod,
		DialTimeout:     30 * time.Second,
	}
	tcpProxy.AddRoute(req.BindAddress, channelProxy)
	rportfwd := rportfwd.Portfwds.Add(tcpProxy, channelProxy)

	go func() {
		err := tcpProxy.Run()
		if err != nil {
			log.Printf("Proxy error %s", err)
		}
	}()
	resp.BindAddress = req.BindAddress
	resp.ForwardAddress = req.ForwardAddress
	resp.BindPort = req.ForwardPort
	resp.ForwardPort = req.ForwardPort
	resp.ID = uint32(rportfwd.ID)

	data, _ := proto.Marshal(resp)
	connection.Send <- &pb.Envelope{
		ID:   envelope.ID,
		Data: data,
	}
}

func rportFwdStopListenerHandler(envelope *pb.Envelope, connection *transports.Connection) {
	req := &pb.RportFwdStopListenerReq{}
	resp := &pb.RportFwdListener{Response: &commonpb.Response{}}
	err := proto.Unmarshal(envelope.Data, req)
	if err != nil {
		resp.Response.Err = err.Error()
		data, _ := proto.Marshal(resp)
		connection.Send <- &pb.Envelope{
			ID:   envelope.ID,
			Data: data,
		}
		return
	}

	rportfwd := rportfwd.Portfwds.Remove(int(req.ID))
	if rportfwd != nil {
		resp.ID = uint32(rportfwd.ID)
		resp.BindAddress = rportfwd.ChannelProxy.BindAddr
		resp.ForwardAddress = rportfwd.ChannelProxy.RemoteAddr
	} else {
		resp.Response.Err = "Invalid ID\n"
	}

	data, _ := proto.Marshal(resp)
	connection.Send <- &pb.Envelope{
		ID:   envelope.ID,
		Data: data,
	}
}
