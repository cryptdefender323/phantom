package handlers


import (
	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/pivots"
	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

var (
	genericPivotHandlers = map[uint32]TunnelHandler{
		pb.MsgPivotListenersReq:     pivotListenersHandler,
		pb.MsgPivotStartListenerReq: pivotStartListenerHandler,
		pb.MsgPivotStopListenerReq:  pivotStopListenerHandler,
		pb.MsgPivotPeerEnvelope:     pivotPeerEnvelopeHandler,
	}
)

func GetPivotHandlers() map[uint32]TunnelHandler {
	return genericPivotHandlers
}

func pivotListenersHandler(envelope *pb.Envelope, connection *transports.Connection) {
	data, _ := proto.Marshal(&pb.PivotListeners{
		Listeners: pivots.GetListeners(),
		Response:  &commonpb.Response{},
	})
	connection.Send <- &pb.Envelope{
		ID:   envelope.ID,
		Data: data,
	}
}

func pivotStartListenerHandler(envelope *pb.Envelope, connection *transports.Connection) {
	req := &pb.PivotStartListenerReq{}
	resp := &pb.PivotListener{Response: &commonpb.Response{}}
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

	if createListener, ok := pivots.SupportedPivotListeners[req.Type]; ok {
		listener, err := createListener(req.BindAddress, connection.Send, req.Options...)
		if err != nil {
			resp.Response.Err = err.Error()
			data, _ := proto.Marshal(resp)
			connection.Send <- &pb.Envelope{
				ID:   envelope.ID,
				Data: data,
			}
			return
		}
		go listener.Start()
		pivots.AddListener(listener)
		data, _ := proto.Marshal(listener.ToProtobuf())
		connection.Send <- &pb.Envelope{
			ID:   envelope.ID,
			Data: data,
		}
	} else {
		resp.Response.Err = "Unsupported pivot listener type"
		data, _ := proto.Marshal(resp)
		connection.Send <- &pb.Envelope{
			ID:   envelope.ID,
			Data: data,
		}
	}
}

func pivotStopListenerHandler(envelope *pb.Envelope, connection *transports.Connection) {
	req := &pb.PivotStopListenerReq{}
	resp := &pb.PivotListener{Response: &commonpb.Response{}}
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
	pivots.StopListener(req.ID)
	pivots.RemoveListener(req.ID)
	connection.Send <- &pb.Envelope{
		ID:   envelope.ID,
		Data: []byte{},
	}
}

func pivotPeerEnvelopeHandler(envelope *pb.Envelope, connection *transports.Connection) {
	nextPeerID, sent, err := pivots.SendToPeer(envelope)
	if !sent {
		log.Printf("Send to peer failed, report peer failure upstream ...")
		if nextPeerID == 0 {
			return
		}
		errStr := ""
		if err != nil {
			errStr = err.Error()
		}
		data, _ := proto.Marshal(&pb.PivotPeerFailure{
			PeerID: nextPeerID,
			Type:   pb.PeerFailureType_SEND_FAILURE,
			Err:    errStr,
		})
		connection.Send <- &pb.Envelope{
			Type: pb.MsgPivotPeerFailure,
			Data: data,
		}
	}
}
