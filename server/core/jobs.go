package core


import (
	"sync"

	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
)

var (
	Jobs = &jobs{
		active: &sync.Map{},
	}
	jobID = 0
)

type Job struct {
	ID           int
	Name         string
	Description  string
	Protocol     string
	Port         uint16
	Domains      []string
	JobCtrl      chan bool
	PersistentID string
	ProfileName  string
}

func (j *Job) ToProtobuf() *clientpb.Job {
	return &clientpb.Job{
		ID:          uint32(j.ID),
		Name:        j.Name,
		Description: j.Description,
		Protocol:    j.Protocol,
		Port:        uint32(j.Port),
		Domains:     j.Domains,
		ProfileName: j.ProfileName,
	}
}

type jobs struct {
	active *sync.Map
}

func (j *jobs) All() []*Job {
	all := []*Job{}
	j.active.Range(func(key, value interface{}) bool {
		all = append(all, value.(*Job))
		return true
	})
	return all
}

func (j *jobs) Add(job *Job) {
	j.active.Store(job.ID, job)
	EventBroker.Publish(Event{
		Job:       job,
		EventType: consts.JobStartedEvent,
	})
}

func (j *jobs) Remove(job *Job) {
	_, ok := j.active.LoadAndDelete(job.ID)
	if ok {
		EventBroker.Publish(Event{
			Job:       job,
			EventType: consts.JobStoppedEvent,
		})
	}
}

func (j *jobs) Get(jobID int) *Job {
	if jobID <= 0 {
		return nil
	}
	val, ok := j.active.Load(jobID)
	if ok {
		return val.(*Job)
	}
	return nil
}

func NextJobID() int {
	newID := jobID + 1
	jobID++
	return newID
}
