package core


import (
	"sync"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/cryptography"
	"github.com/gofrs/uuid"
	"google.golang.org/protobuf/proto"
)

const (
	PivotTransportName = "pivot"
)

var (
	PivotSessions = &sync.Map{}
)

type Pivot struct {
	ID                   string
	OriginID             int64
	ImplantConn          *ImplantConnection
	ImmediateImplantConn *ImplantConnection
	CipherCtx            *cryptography.CipherContext
	Peers                []*phantompb.PivotPeer
}

func (p *Pivot) Start() {
	go func() {
		defer func() {
			coreLog.Debugf("pivot session %s send loop closing (origin id: %d)", p.ID, p.OriginID)
		}()
		for envelope := range p.ImplantConn.Send {
			envelopeData, err := proto.Marshal(envelope)
			if err != nil {
				coreLog.Errorf("failed to marshal envelope: %v", err)
				continue
			}
			ciphertext, err := p.CipherCtx.Encrypt(envelopeData)
			if err != nil {
				coreLog.Errorf("failed to encrypt envelope: %v", err)
				continue
			}
			peerEnvelopeData, _ := proto.Marshal(&phantompb.PivotPeerEnvelope{
				Type:  envelope.Type,
				Peers: p.Peers,
				Data:  ciphertext,
			})
			if err != nil {
				coreLog.Errorf("failed to wrap pivot peer envelope: %v", err)
				continue
			}
			p.ImmediateImplantConn.Send <- &phantompb.Envelope{
				Type: phantompb.MsgPivotPeerEnvelope,
				Data: peerEnvelopeData,
			}
		}
	}()
}

func NewPivotSession(chain []*phantompb.PivotPeer) *Pivot {
	id, _ := uuid.NewV4()
	return &Pivot{
		ID:    id.String(),
		Peers: chain,
	}
}

type PivotGraphEntry struct {
	PeerID    int64
	SessionID string
	Name      string

	Children map[int64]*PivotGraphEntry
}

func (e *PivotGraphEntry) ToProtobuf() *clientpb.PivotGraphEntry {
	children := []*clientpb.PivotGraphEntry{}
	for _, child := range e.Children {
		children = append(children, child.ToProtobuf())
	}
	return &clientpb.PivotGraphEntry{
		PeerID:   e.PeerID,
		Session:  Sessions.Get(e.SessionID).ToProtobuf(),
		Name:     e.Name,
		Children: children,
	}
}

func (e *PivotGraphEntry) Insert(input *PivotGraphEntry) {
	if _, ok := e.Children[input.PeerID]; !ok {
		e.Children[input.PeerID] = input
	}
}

func (e *PivotGraphEntry) FindEntryByPeerID(peerID int64) *PivotGraphEntry {
	if e.PeerID == peerID {
		return e
	}
	for _, entry := range e.Children {
		childEntry := entry.FindEntryByPeerID(peerID)
		if childEntry != nil {
			return childEntry
		}
	}
	return nil
}

func (e *PivotGraphEntry) AllChildren() []*PivotGraphEntry {
	children := []*PivotGraphEntry{}
	coreLog.Debugf("parent: %v", e)
	for _, child := range e.Children {
		children = append(children, child)
		children = append(children, child.AllChildren()...)
	}
	coreLog.Debugf("parent: %v, all children: %v", e, children)
	return children
}

func findAllChildrenByPeerID(peerID int64) []*PivotGraphEntry {
	children := []*PivotGraphEntry{}
	for _, topLevelEntry := range PivotGraph() {
		entry := topLevelEntry.FindEntryByPeerID(peerID)
		coreLog.Debugf("top level entry: %v, found: %v", topLevelEntry, entry)
		if entry != nil {
			children = entry.AllChildren()
			break
		}
	}
	return children
}

func PivotGraph() []*PivotGraphEntry {
	graph := []*PivotGraphEntry{}

	for _, session := range Sessions.All() {
		if session.Connection.Transport == PivotTransportName {
			continue
		}
		graph = append(graph, &PivotGraphEntry{
			PeerID:    session.PeerID,
			SessionID: session.ID,
			Name:      session.Name,
			Children:  make(map[int64]*PivotGraphEntry),
		})
	}
	for _, topLevel := range graph {
		coreLog.Debugf("[graph] top level: %v", topLevel)
		insertImmediateChildren(topLevel, 1)
	}
	return graph
}

func insertImmediateChildren(entry *PivotGraphEntry, depth int) {
	PivotSessions.Range(func(key, value interface{}) bool {
		pivot := value.(*Pivot)
		if len(pivot.Peers) != depth+1 {
			return true
		}
		session := Sessions.FromImplantConnection(pivot.ImplantConn)
		if session == nil {
			coreLog.Warnf("[graph] session not found for pivot: %v", pivot)
			return true
		}
		coreLog.Debugf("[graph] entry: %v, pivot: %v", entry.Name, pivot)
		if pivot.Peers[1].PeerID == entry.PeerID {
			child := &PivotGraphEntry{
				PeerID:    pivot.OriginID,
				SessionID: session.ID,
				Name:      session.Name,
				Children:  make(map[int64]*PivotGraphEntry),
			}
			coreLog.Debugf("[graph] entry: %v, found child: %v", entry.Name, child.Name)
			entry.Insert(child)
		}
		return true
	})

	for _, child := range entry.Children {
		insertImmediateChildren(child, depth+1)
	}
}
