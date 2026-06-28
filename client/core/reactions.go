package core


import (
	"sync"

	consts "github.com/cryptdefender3232/phantom/client/constants"
)

var (
	Reactions = &reactions{
		reactionMap: map[string][]Reaction{},
		mutex:       &sync.RWMutex{},
	}

	ReactableEvents = []string{
		consts.SessionOpenedEvent,
		consts.SessionUpdateEvent,
		consts.SessionClosedEvent,
		consts.BeaconRegisteredEvent,
		consts.CanaryEvent,
		consts.WatchtowerEvent,
		consts.LootAddedEvent,
		consts.LootRemovedEvent,

	}
)

type reactions struct {
	reactionMap map[string][]Reaction
	mutex       *sync.RWMutex
	reactionID  int
}

func (r *reactions) Add(reaction Reaction) Reaction {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.reactionID++
	reaction.ID = r.reactionID
	if eventActions, ok := r.reactionMap[reaction.EventType]; ok {
		r.reactionMap[reaction.EventType] = append(eventActions, reaction)
	} else {
		r.reactionMap[reaction.EventType] = []Reaction{reaction}
	}
	return reaction
}

func (r *reactions) Remove(reactionID int) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	for eventType, eventReactions := range r.reactionMap {
		for index, reaction := range eventReactions {
			if reaction.ID == reactionID {
				r.reactionMap[eventType] = append(eventReactions[:index], eventReactions[index+1:]...)
				return true
			}
		}
	}
	return false
}

func (r *reactions) On(eventType string) []Reaction {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	if reactions, ok := r.reactionMap[eventType]; ok {
		tmp := make([]Reaction, len(reactions))
		copy(tmp, reactions)
		return tmp
	}
	return []Reaction{}
}

func (r *reactions) All() []Reaction {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	reactions := []Reaction{}
	for _, eventReactions := range r.reactionMap {
		reactions = append(reactions, eventReactions...)
	}
	return reactions
}

type Reaction struct {
	ID        int      `json:"-"`
	EventType string   `json:"event_type"`
	Commands  []string `json:"commands"`
}
