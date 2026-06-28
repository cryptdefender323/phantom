package core


import (
	"errors"
	"sync"
	"time"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports/mtls"
	"github.com/cryptdefender3232/phantom/implant/phantom/transports/wireguard"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/gofrs/uuid"

	consts "github.com/cryptdefender3232/phantom/client/constants"
)

var (
	sessionsLog = log.NamedLogger("core", "sessions")

	Sessions = &sessions{
		sessions: &sync.Map{},
	}

	ErrUnknownMessageType = errors.New("unknown message type")

	ErrImplantTimeout = errors.New("implant timeout")
)

type Session struct {
	ID                string
	Name              string
	Hostname          string
	Username          string
	UUID              string
	UID               string
	GID               string
	OS                string
	Version           string
	Arch              string
	PID               int32
	Filename          string
	Connection        *ImplantConnection
	ActiveC2          string
	ReconnectInterval int64
	ProxyURL          string
	PollTimeout       int64
	Burned            bool
	Extensions        []string
	ConfigID          string
	PeerID            int64
	Locale            string
	FirstContact      int64
	Integrity         string
}

func (s *Session) LastCheckin() time.Time {
	return s.Connection.GetLastMessage()
}

func (s *Session) IsDead() bool {
	sessionsLog.Debugf("Checking health of %s", s.ID)
	sessionsLog.Debugf("Last checkin was %v", s.LastCheckin())
	padding := time.Duration(10 * time.Second)
	timePassed := time.Since(s.LastCheckin())
	reconnect := time.Duration(s.ReconnectInterval)
	pollTimeout := time.Duration(s.PollTimeout)
	if timePassed < reconnect+padding && timePassed < pollTimeout+padding {
		sessionsLog.Debugf("Last message within reconnect interval / poll timeout + padding")
		return false
	}
	if s.Connection.Transport == consts.MtlsStr {
		if timePassed < mtls.PingInterval+padding {
			sessionsLog.Debugf("Last message within ping interval with padding")
			return false
		}
	}
	if s.Connection.Transport == consts.WGStr {
		if timePassed < wireguard.PingInterval+padding {
			sessionsLog.Debugf("Last message with ping interval with padding")
			return false
		}
	}
	if s.Connection.Transport == "pivot" {
		if time.Since(s.Connection.GetLastMessage()) < time.Duration(time.Minute)+padding {
			sessionsLog.Debugf("Last message within pivot/server ping interval with padding")
			return false
		}
	}
	return true
}

func (s *Session) ToProtobuf() *clientpb.Session {
	return &clientpb.Session{
		ID:                s.ID,
		Name:              s.Name,
		Hostname:          s.Hostname,
		Username:          s.Username,
		UUID:              s.UUID,
		UID:               s.UID,
		GID:               s.GID,
		OS:                s.OS,
		Version:           s.Version,
		Arch:              s.Arch,
		Transport:         s.Connection.Transport,
		RemoteAddress:     s.Connection.RemoteAddress,
		PID:               int32(s.PID),
		Filename:          s.Filename,
		LastCheckin:       s.LastCheckin().Unix(),
		ActiveC2:          s.ActiveC2,
		IsDead:            s.IsDead(),
		ReconnectInterval: s.ReconnectInterval,
		ProxyURL:          s.ProxyURL,
		Burned:            s.Burned,
		PeerID:            s.PeerID,
		Locale:            s.Locale,
		FirstContact:      s.FirstContact,
		Integrity:         s.Integrity,
	}
}

func (s *Session) Request(msgType uint32, timeout time.Duration, data []byte) ([]byte, error) {
	resp := make(chan *phantompb.Envelope)
	reqID := EnvelopeID()
	s.Connection.RespMutex.Lock()
	s.Connection.Resp[reqID] = resp
	s.Connection.RespMutex.Unlock()
	defer func() {
		s.Connection.RespMutex.Lock()
		defer s.Connection.RespMutex.Unlock()
		delete(s.Connection.Resp, reqID)
	}()
	if timeout == 0 {
		timeout = 60 * time.Second
	}
	select {
	case s.Connection.Send <- &phantompb.Envelope{
		ID:   reqID,
		Type: msgType,
		Data: data,
	}:
	case <-time.After(timeout):
		return nil, ErrImplantTimeout
	}

	var respEnvelope *phantompb.Envelope
	select {
	case respEnvelope = <-resp:
	case <-time.After(timeout):
		return nil, ErrImplantTimeout
	}
	if respEnvelope.UnknownMessageType {
		return nil, ErrUnknownMessageType
	}
	return respEnvelope.Data, nil
}

type sessions struct {
	sessions *sync.Map
}

func (s *sessions) All() []*Session {
	all := []*Session{}
	s.sessions.Range(func(key, value interface{}) bool {
		all = append(all, value.(*Session))
		return true
	})
	return all
}

func (s *sessions) Get(sessionID string) *Session {
	if val, ok := s.sessions.Load(sessionID); ok {
		return val.(*Session)
	}
	return nil
}

func (s *sessions) Add(session *Session) *Session {
	s.sessions.Store(session.ID, session)
	EventBroker.Publish(Event{
		EventType: consts.SessionOpenedEvent,
		Session:   session,
	})
	return session
}

func (s *sessions) Remove(sessionID string) {
	val, ok := s.sessions.Load(sessionID)
	if !ok {
		return
	}
	parentSession := val.(*Session)
	children := findAllChildrenByPeerID(parentSession.PeerID)
	s.sessions.Delete(parentSession.ID)
	coreLog.Debugf("Removing %d children of session %s (%v)", len(children), parentSession.ID, children)
	for _, child := range children {
		childSession, ok := s.sessions.LoadAndDelete(child.SessionID)
		if ok {
			PivotSessions.Delete(childSession.(*Session).Connection.ID)
			EventBroker.Publish(Event{
				EventType: consts.SessionClosedEvent,
				Session:   childSession.(*Session),
			})
		}
	}

	EventBroker.Publish(Event{
		EventType: consts.SessionClosedEvent,
		Session:   parentSession,
	})
}

func NewSession(implantConn *ImplantConnection) *Session {
	implantConn.UpdateLastMessage()
	return &Session{
		ID:           nextSessionID(),
		Connection:   implantConn,
		FirstContact: time.Now().Unix(),
		Integrity:    "-",
	}
}

func (s *sessions) FromImplantConnection(conn *ImplantConnection) *Session {
	var found *Session
	s.sessions.Range(func(key, value interface{}) bool {
		if value.(*Session).Connection.ID == conn.ID {
			found = value.(*Session)
			return false
		}
		return true
	})
	return found
}

func nextSessionID() string {
	id, _ := uuid.NewV4()
	return id.String()
}

func (s *sessions) UpdateSession(session *Session) *Session {
	s.sessions.Store(session.ID, session)
	EventBroker.Publish(Event{
		EventType: consts.SessionUpdateEvent,
		Session:   session,
	})
	return session
}
