package rpc


import (
	"context"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"google.golang.org/protobuf/proto"
)

var (
	toImplantCacheSocks = socksDataCache{mutex: &sync.RWMutex{}, cache: map[uint64]map[uint64]*phantompb.SocksData{}, lastActivity: map[uint64]time.Time{}}

	fromImplantCacheSocks = socksDataCache{mutex: &sync.RWMutex{}, cache: map[uint64]map[uint64]*phantompb.SocksData{}, lastActivity: map[uint64]time.Time{}}
)

type socksDataCache struct {
	mutex        *sync.RWMutex
	cache        map[uint64]map[uint64]*phantompb.SocksData
	lastActivity map[uint64]time.Time
}

func (c *socksDataCache) Add(tunnelID uint64, sequence uint64, tunnelData *phantompb.SocksData) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, ok := c.cache[tunnelID]; !ok {
		c.cache[tunnelID] = map[uint64]*phantompb.SocksData{}
	}

	c.cache[tunnelID][sequence] = tunnelData
}

func (c *socksDataCache) Get(tunnelID uint64, sequence uint64) (*phantompb.SocksData, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if _, ok := c.cache[tunnelID]; !ok {
		return nil, false
	}

	val, ok := c.cache[tunnelID][sequence]

	return val, ok
}

func (c *socksDataCache) DeleteTun(tunnelID uint64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.cache, tunnelID)
	delete(c.lastActivity, tunnelID)
}

func (c *socksDataCache) DeleteSeq(tunnelID uint64, sequence uint64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, ok := c.cache[tunnelID]; !ok {
		return
	}

	delete(c.cache[tunnelID], sequence)
}

func (c *socksDataCache) recordActivity(tunnelID uint64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.lastActivity[tunnelID] = time.Now()
}


const (
	writeTimeout            = 5 * time.Second
	batchSize               = 100
	inactivityCheckInterval = 4 * time.Second
	inactivityTimeout       = 15 * time.Second
	ToImplantTickerInterval = 10 * time.Millisecond
	ToClientTickerInterval  = 5 * time.Millisecond
)

func (s *Server) SocksProxy(stream rpcpb.PhantomRPC_SocksProxyServer) error {
	errChan := make(chan error, 2)
	defer close(errChan)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	connDone := make(chan struct{})
	defer close(connDone)

	var wg sync.WaitGroup
	defer wg.Wait()

	activeTunnels := make(map[uint64]bool)
	var tunnelMutex sync.Mutex

	defer func() {
		tunnelMutex.Lock()
		for tunnelID := range activeTunnels {
			if tunnel := core.SocksTunnels.Get(tunnelID); tunnel != nil {
				rpcLog.Infof("Cleaning up tunnel %d on proxy closure", tunnelID)
				close(tunnel.FromImplant)
				tunnel.Client = nil
				s.CloseSocks(context.Background(), &phantompb.Socks{TunnelID: tunnelID})
			}
		}
		tunnelMutex.Unlock()
	}()

	for {
		select {
		case err := <-errChan:
			rpcLog.Errorf("SocksProxy error: %v", err)
			return err
		default:
		}

		fromClient, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			rpcLog.Warnf("Error on stream recv %s", err)
			return rpcError(err)
		}
		if fromClient == nil {
			continue
		}
		if fromClient.Request == nil {
			rpcLog.Warnf("Ignoring SOCKS frame with missing request metadata for tunnel %d", fromClient.TunnelID)
			continue
		}

		tunnelMutex.Lock()
		activeTunnels[fromClient.TunnelID] = true
		tunnelMutex.Unlock()

		tunnel := core.SocksTunnels.Get(fromClient.TunnelID)
		if tunnel == nil {
			continue
		}

		if tunnel.Client == nil {
			tunnel.Client = stream
			tunnel.FromImplant = make(chan *phantompb.SocksData, 100)

			wg.Add(1)
			go func(tunnelID uint64) {
				defer wg.Done()
				defer func() {
					if r := recover(); r != nil {
						rpcLog.Errorf("Recovered from panic in monitor: %v", r)
						errChan <- fmt.Errorf("monitor goroutine panic: %v", r)
						cancel()
					}
				}()

				ticker := time.NewTicker(inactivityCheckInterval)
				defer ticker.Stop()

				for {
					select {
					case <-ctx.Done():
						return
					case <-connDone:
						return
					case <-ticker.C:
						tunnel := core.SocksTunnels.Get(tunnelID)
						if tunnel == nil || tunnel.Client == nil {
							return
						}
						session := core.Sessions.Get(tunnel.SessionID)

						toImplantCacheSocks.mutex.RLock()
						fromImplantCacheSocks.mutex.RLock()
						toLastActivity := toImplantCacheSocks.lastActivity[tunnelID]
						fromLastActivity := fromImplantCacheSocks.lastActivity[tunnelID]
						toImplantCacheSocks.mutex.RUnlock()
						fromImplantCacheSocks.mutex.RUnlock()

						if time.Since(toLastActivity) > inactivityTimeout && time.Since(fromLastActivity) > inactivityTimeout {
							s.CloseSocks(context.Background(), &phantompb.Socks{TunnelID: tunnelID})
							return
						}

						if tunnel.Client == nil || session == nil {
							s.CloseSocks(context.Background(), &phantompb.Socks{TunnelID: tunnelID})
							return
						}

					}
				}
			}(fromClient.TunnelID)

			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					if r := recover(); r != nil {
						rpcLog.Errorf("Recovered from panic in client sender: %v", r)
						errChan <- fmt.Errorf("client sender panic: %v", r)
						cancel()
					}
				}()

				pendingData := make(map[uint64]*phantompb.SocksData)
				ticker := time.NewTicker(ToClientTickerInterval)
				defer ticker.Stop()

				for {
					select {
					case <-ctx.Done():
						return
					case <-connDone:
						return
					case tunnelData, ok := <-tunnel.FromImplant:
						if !ok {
							return
						}

						if tunnelData.CloseConn {
							s.CloseSocks(context.Background(), &phantompb.Socks{TunnelID: fromClient.TunnelID})
							return
						}

						sequence := tunnelData.Sequence
						fromImplantCacheSocks.Add(fromClient.TunnelID, sequence, tunnelData)
						pendingData[sequence] = tunnelData
						fromImplantCacheSocks.recordActivity(fromClient.TunnelID)

					case <-ticker.C:
						if tunnel.Client == nil {
							return
						}
						if len(pendingData) == 0 {
							continue
						}

						expectedSequence := atomic.LoadUint64(&tunnel.FromImplantSequence)
						processed := 0

						for i := 0; i < batchSize && processed < len(pendingData); i++ {
							data, exists := pendingData[expectedSequence]
							if !exists {
								break
							}

							func() {
								defer func() {
									if r := recover(); r != nil {
										errChan <- fmt.Errorf("Client sender panic: %v", r)
									}
								}()

								err := stream.Send(&phantompb.SocksData{
									CloseConn: data.CloseConn,
									TunnelID:  data.TunnelID,
									Data:      data.Data,
								})

								if err != nil {
									rpcLog.Errorf("Send error: %v", err)
									return
								}

								delete(pendingData, expectedSequence)
								fromImplantCacheSocks.DeleteSeq(fromClient.TunnelID, expectedSequence)
								atomic.AddUint64(&tunnel.FromImplantSequence, 1)
								expectedSequence++
								processed++
							}()
						}

					}
				}
			}()

			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					if r := recover(); r != nil {
						rpcLog.Errorf("Recovered from panic in agent sender: %v", r)
						errChan <- fmt.Errorf("agent sender panic: %v", r)
						cancel()
					}
				}()

				pendingData := make(map[uint64]*phantompb.SocksData)
				ticker := time.NewTicker(ToImplantTickerInterval)
				defer ticker.Stop()

				for {
					select {
					case <-ctx.Done():
						return
					case <-connDone:
						return
					case <-ticker.C:
						if tunnel.Client == nil {
							return
						}
						sequence := atomic.LoadUint64(&tunnel.ToImplantSequence)

						func() {
							defer func() {
								if r := recover(); r != nil {
									rpcLog.Errorf("Recovered from processing panic: %v", r)
								}
							}()

							for {
								recv, ok := toImplantCacheSocks.Get(fromClient.TunnelID, sequence)
								if !ok {
									break
								}
								if fromClient.Request == nil {
									rpcLog.Error("Missing request metadata for SOCKS tunnel")
									break
								}

								session := core.Sessions.Get(fromClient.Request.SessionID)
								if session == nil {
									rpcLog.Error("Session not found")
									break
								}

								data, err := proto.Marshal(recv)
								if err != nil {
									rpcLog.Errorf("Failed to marshal data: %v", err)
									continue
								}

								select {
								case session.Connection.Send <- &phantompb.Envelope{
									Type: phantompb.MsgSocksData,
									Data: data,
								}:
									toImplantCacheSocks.DeleteSeq(fromClient.TunnelID, sequence)
									atomic.AddUint64(&tunnel.ToImplantSequence, 1)
									sequence++
								case <-time.After(writeTimeout):
									rpcLog.Error("Write timeout to implant")
									pendingData[sequence] = recv
									break
								}
							}
						}()
					}
				}
			}()
		}

		toImplantCacheSocks.Add(fromClient.TunnelID, fromClient.Sequence, fromClient)
	}
}

func (s *Server) CreateSocks(ctx context.Context, req *phantompb.Socks) (*phantompb.Socks, error) {
	session := core.Sessions.Get(req.SessionID)
	if session == nil {
		return nil, ErrInvalidSessionID
	}
	tunnel := core.SocksTunnels.Create(session.ID)
	if tunnel == nil {
		return nil, ErrTunnelInitFailure
	}

	return &phantompb.Socks{
		SessionID: session.ID,
		TunnelID:  tunnel.ID,
	}, nil
}

func (s *Server) CloseSocks(ctx context.Context, req *phantompb.Socks) (*commonpb.Empty, error) {
	defer func() {
		if r := recover(); r != nil {
			rpcLog.Errorf("Recovered from panic in CloseSocks for tunnel %d: %v", req.TunnelID, r)
		}
	}()

	tunnel := core.SocksTunnels.Get(req.TunnelID)
	if tunnel != nil {
		if session := core.Sessions.Get(tunnel.SessionID); session != nil {
			data, _ := proto.Marshal(&phantompb.SocksData{
				TunnelID:  req.TunnelID,
				CloseConn: true,
			})
			session.Connection.Send <- &phantompb.Envelope{
				Type: phantompb.MsgSocksData,
				Data: data,
			}
		}
		time.Sleep(100 * time.Millisecond)
		tunnel.Client = nil
		if tunnel.FromImplant != nil {
			select {
			case _, ok := <-tunnel.FromImplant:
				if ok {
					close(tunnel.FromImplant)
				}
			default:
				close(tunnel.FromImplant)
			}
			tunnel.FromImplant = nil
		}
	}

	toImplantCacheSocks.DeleteTun(req.TunnelID)
	fromImplantCacheSocks.DeleteTun(req.TunnelID)

	if err := core.SocksTunnels.Close(req.TunnelID); err != nil {
		rpcLog.Errorf("Error closing tunnel %d: %v", req.TunnelID, err)
	}

	return &commonpb.Empty{}, nil
}
