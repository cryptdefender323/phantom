package handlers


import (
	"fmt"

	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/cryptography"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/gofrs/uuid"
	"google.golang.org/protobuf/proto"
)

var (
	pivotLog = log.NamedLogger("handlers", "pivot")
)

func pivotPeerEnvelopeHandler(implantConn *core.ImplantConnection, data []byte) *phantompb.Envelope {
	pivotLog.Debugf("received pivot peer envelope ...")
	peerEnvelope := &phantompb.PivotPeerEnvelope{}
	err := proto.Unmarshal(data, peerEnvelope)
	if err != nil {
		pivotLog.Errorf("failed to parse outermost peer envelope")
		return nil
	}

	var resp *phantompb.Envelope
	switch peerEnvelope.Type {
	case phantompb.MsgPivotServerKeyExchange:
		resp = serverKeyExchange(implantConn, peerEnvelope)
	case phantompb.MsgPivotSessionEnvelope:
		resp = sessionEnvelopeHandler(implantConn, peerEnvelope)
	}

	return resp
}

func sessionEnvelopeHandler(implantConn *core.ImplantConnection, peerEnvelope *phantompb.PivotPeerEnvelope) *phantompb.Envelope {
	pivotSessionID := uuid.FromBytesOrNil(peerEnvelope.PivotSessionID).String()
	if pivotSessionID == "" {
		pivotLog.Errorf("failed to parse pivot session id from peer envelope")
		return nil
	}
	pivotLog.Debugf("session envelope pivot session ID = %s", pivotSessionID)
	pivotEntry, ok := core.PivotSessions.Load(pivotSessionID)
	if !ok {
		pivotLog.Errorf("pivot session id '%s' not found", pivotSessionID)
		return nil
	}
	pivot := pivotEntry.(*core.Pivot)
	plaintext, err := pivot.CipherCtx.Decrypt(peerEnvelope.Data)
	if err != nil {
		pivotLog.Errorf("failed to decrypt pivot session data: %v", err)
		return nil
	}
	envelope := &phantompb.Envelope{}
	err = proto.Unmarshal(plaintext, envelope)
	if err != nil {
		pivotLog.Errorf("failed to unmarshal pivot session data: %v", err)
		return nil
	}

	go handlePivotEnvelope(pivot, envelope)

	return nil
}

func handlePivotEnvelope(pivot *core.Pivot, envelope *phantompb.Envelope) {
	pivotLog.Debugf("pivot session %s received envelope: %v", pivot.ID, envelope.Type)
	handlers := GetNonPivotHandlers()
	pivot.ImplantConn.UpdateLastMessage()
	if envelope.ID != 0 {
		pivot.ImplantConn.RespMutex.RLock()
		defer pivot.ImplantConn.RespMutex.RUnlock()
		if resp, ok := pivot.ImplantConn.Resp[envelope.ID]; ok {
			resp <- envelope
		}
	} else if handler, ok := handlers[envelope.Type]; ok {
		respEnvelope := handler(pivot.ImplantConn, envelope.Data)
		if respEnvelope != nil {
			go func() {
				pivot.ImplantConn.Send <- respEnvelope
			}()
		}
	} else if envelope.Type == phantompb.MsgPivotServerPing {
		pivotServerPingHandler(pivot)
	} else {
		pivotLog.Errorf("no pivot handler for envelope type %v", envelope.Type)
	}
}

func pivotPeerFailureHandler(implantConn *core.ImplantConnection, data []byte) *phantompb.Envelope {
	peerFailure := &phantompb.PivotPeerFailure{}
	err := proto.Unmarshal(data, peerFailure)
	if err != nil {
		pivotLog.Errorf("failed to parse peer failure message: %v", err)
		return nil
	}
	pivotLog.Errorf("pivot peer failure received: %v", peerFailure)

	reportingSession := core.Sessions.FromImplantConnection(implantConn)
	if reportingSession == nil {
		pivotLog.Warn("ignoring pivot peer failure from unknown session")
		return nil
	}

	targetSessionIDs := map[string]struct{}{}
	targetPivotIDs := map[string]struct{}{}
	core.PivotSessions.Range(func(key, value interface{}) bool {
		pivot := value.(*core.Pivot)
		reporterIdx := pivotPeerIndex(pivot.Peers, reportingSession.PeerID)
		if reporterIdx <= 0 {
			return true
		}
		if pivot.Peers[reporterIdx-1].PeerID != peerFailure.PeerID {
			return true
		}

		targetPivotIDs[pivot.ID] = struct{}{}
		if pivot.OriginID != peerFailure.PeerID {
			return true
		}

		session := core.Sessions.FromImplantConnection(pivot.ImplantConn)
		if session != nil {
			targetSessionIDs[session.ID] = struct{}{}
		}
		return true
	})

	if len(targetSessionIDs) == 0 {
		pivotLog.Warnf("ignoring unauthorized pivot peer failure from %d for %d", reportingSession.PeerID, peerFailure.PeerID)
		return nil
	}

	for sessionID := range targetSessionIDs {
		core.Sessions.Remove(sessionID)
	}
	for pivotID := range targetPivotIDs {
		core.PivotSessions.Delete(pivotID)
	}
	return nil
}

func pivotPeerIndex(peers []*phantompb.PivotPeer, peerID int64) int {
	for idx, peer := range peers {
		if peer.PeerID == peerID {
			return idx
		}
	}
	return -1
}

func pivotServerPingHandler(pivot *core.Pivot) {
	pivot.ImplantConn.UpdateLastMessage()
	pivot.ImmediateImplantConn.UpdateLastMessage()
}

func serverKeyExchange(implantConn *core.ImplantConnection, peerEnvelope *phantompb.PivotPeerEnvelope) *phantompb.Envelope {
	if len(peerEnvelope.Peers) < 2 {
		pivotLog.Errorf("pivot peer list too small (%d)", len(peerEnvelope.Peers))
		return nil
	}

	serverKeyEx := &phantompb.PivotServerKeyExchange{}
	err := proto.Unmarshal(peerEnvelope.Data, serverKeyEx)
	if err != nil {
		pivotLog.Errorf("failed to parse pivot server key exchange: %v", err)
		return nil
	}
	if len(serverKeyEx.SessionKey) < 32 {
		pivotLog.Errorf("pivot server key exchange field too small (%d)", len(serverKeyEx.SessionKey))
		return nil
	}

	var publicKeyDigest [32]byte
	copy(publicKeyDigest[:], serverKeyEx.SessionKey[:32])
	implantBuild, err := db.ImplantBuildByPublicKeyDigest(publicKeyDigest)
	if err != nil || implantBuild == nil {
		pivotLog.Warn("Unknown public key digest")
		return nil
	}

	serverKeyPair := cryptography.AgeServerKeyPair()
	rawSessionKey, err := cryptography.AgeKeyExFromImplant(
		serverKeyPair.Private,
		implantBuild.PeerPrivateKey,
		serverKeyEx.SessionKey[32:],
	)
	if err != nil {
		pivotLog.Warn("Failed to decrypt session key from origin")
		return nil
	}
	sessionKey, err := cryptography.KeyFromBytes(rawSessionKey)
	if err != nil {
		pivotLog.Warn("Failed to create session key from bytes")
		return nil
	}
	pivotSession := core.NewPivotSession(peerEnvelope.Peers)
	pivotSession.OriginID = peerEnvelope.Peers[0].PeerID
	pivotSession.CipherCtx = cryptography.NewCipherContext(sessionKey)

	pivotLog.Infof("Pivot session %s created with origin %s and OriginID: %v", pivotSession.ID, peerEnvelope.Peers[0].Name, pivotSession.OriginID)
	pivotLog.Infof("Peers: %v", peerEnvelope.Peers)

	pivotRemoteAddr := peersToString(implantConn.RemoteAddress, peerEnvelope)

	pivotSession.ImplantConn = core.NewImplantConnection(core.PivotTransportName, pivotRemoteAddr)
	pivotSession.ImmediateImplantConn = implantConn
	core.PivotSessions.Store(pivotSession.ID, pivotSession)
	keyExRespEnvelope := MustMarshal(&phantompb.Envelope{
		Type: phantompb.MsgPivotServerKeyExchange,
		Data: MustMarshal(&phantompb.PivotServerKeyExchange{
			SessionKey: uuid.FromStringOrNil(pivotSession.ID).Bytes(),
		}),
	})
	ciphertext, err := pivotSession.CipherCtx.Encrypt(keyExRespEnvelope)
	if err != nil {
		pivotLog.Warn("Failed to encrypt pivot server key exchange response")
		return nil
	}
	peerEnvelopeData, _ := proto.Marshal(&phantompb.PivotPeerEnvelope{
		Peers: pivotSession.Peers,
		Data:  ciphertext,
	})
	if err != nil {
		pivotLog.Warn("Failed to encrypt pivot server key exchange response")
		return nil
	}

	pivotSession.Start()
	return &phantompb.Envelope{
		Type: phantompb.MsgPivotPeerEnvelope,
		Data: peerEnvelopeData,
	}
}

func MustMarshal(msg proto.Message) []byte {
	data, err := proto.Marshal(msg)
	if err != nil {
		pivotLog.Errorf("failed to marshal message: %v", err)
		return nil
	}
	return data
}

func peersToString(remoteAddr string, peerEnvelope *phantompb.PivotPeerEnvelope) string {
	pivotRemoteAddr := remoteAddr
	if 1 < len(peerEnvelope.Peers) {
		for index := len(peerEnvelope.Peers) - 1; 0 < index; index-- {
			pivotRemoteAddr += fmt.Sprintf("->%s", peerEnvelope.Peers[index].Name)
		}
	}
	return pivotRemoteAddr + "->"
}
