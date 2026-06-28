package core


import (
	"sync"

	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
)

var (
	Clients = &clients{
		active: map[int]*Client{},
		mutex:  &sync.Mutex{},
	}

	clientID = 0
)

type Client struct {
	ID       int
	Operator *clientpb.Operator
}

func (c *Client) ToProtobuf() *clientpb.Client {
	return &clientpb.Client{
		ID:       uint32(c.ID),
		Operator: c.Operator,
	}
}

type clients struct {
	mutex  *sync.Mutex
	active map[int]*Client
}

func (cc *clients) Add(client *Client) {
	cc.mutex.Lock()
	defer cc.mutex.Unlock()
	cc.active[client.ID] = client
	EventBroker.Publish(Event{
		EventType: consts.JoinedEvent,
		Client:    client,
	})
}

func (cc *clients) ActiveOperators() []string {
	cc.mutex.Lock()
	defer cc.mutex.Unlock()
	operators := []string{}
	for _, client := range cc.active {
		operators = append(operators, client.Operator.Name)
	}
	return operators
}

func (cc *clients) Remove(clientID int) {
	cc.mutex.Lock()
	defer cc.mutex.Unlock()
	client := cc.active[clientID]
	delete(cc.active, clientID)
	EventBroker.Publish(Event{
		EventType: consts.LeftEvent,
		Client:    client,
	})
}

func nextClientID() int {
	newID := clientID + 1
	clientID++
	return newID
}

func NewClient(operatorName string) *Client {
	return &Client{
		ID: nextClientID(),
		Operator: &clientpb.Operator{
			Name: operatorName,
		},
	}
}
