package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"github.com/cryptdefender3232/phantom/server/log"
)

var (
	beaconRpcLog = log.NamedLogger("rpc", "beacons")
)

func (rpc *Server) GetBeacons(ctx context.Context, req *commonpb.Empty) (*clientpb.Beacons, error) {
	beacons, err := db.ListBeacons()
	if err != nil {
		beaconRpcLog.Errorf("Failed to find db beacons: %s", err)
		return nil, ErrDatabaseFailure
	}
	for id, beacon := range beacons {
		all, completed, err := db.CountTasksByBeaconID(beacon.ID)
		if err != nil {
			beaconRpcLog.Errorf("Task count failed: %s", err)
		}
		beacons[id].TasksCount = all
		beacons[id].TasksCountCompleted = completed
	}
	return &clientpb.Beacons{Beacons: beacons}, nil
}

func (rpc *Server) GetBeacon(ctx context.Context, req *clientpb.Beacon) (*clientpb.Beacon, error) {
	beacon, err := db.BeaconByID(req.ID)
	if err != nil {
		beaconRpcLog.Error(err)
		return nil, ErrDatabaseFailure
	}
	return beacon.ToProtobuf(), nil
}

func (rpc *Server) RmBeacon(ctx context.Context, req *clientpb.Beacon) (*commonpb.Empty, error) {
	beacon, err := db.BeaconByID(req.ID)
	if err != nil {
		beaconRpcLog.Error(err)
		return nil, ErrInvalidBeaconID
	}

	err = db.Session().Where(&models.BeaconTask{
		BeaconID: beacon.ID},
	).Delete(&models.BeaconTask{}).Error
	if err != nil {
		beaconRpcLog.Errorf("Database error: %s", err)
		return nil, ErrDatabaseFailure
	}
	err = db.Session().Delete(beacon).Error
	if err != nil {
		beaconRpcLog.Errorf("Database error: %s", err)
		return nil, ErrDatabaseFailure
	}
	return &commonpb.Empty{}, nil
}

func (rpc *Server) GetBeaconTasks(ctx context.Context, req *clientpb.Beacon) (*clientpb.BeaconTasks, error) {
	beacon, err := db.BeaconByID(req.ID)
	if err != nil {
		return nil, ErrInvalidBeaconID
	}
	tasks, err := db.BeaconTasksByBeaconID(beacon.ID.String())
	if err != nil {
		return nil, rpcError(err)
	}
	return &clientpb.BeaconTasks{Tasks: tasks}, nil
}

func (rpc *Server) GetBeaconTaskContent(ctx context.Context, req *clientpb.BeaconTask) (*clientpb.BeaconTask, error) {
	task, err := db.BeaconTaskByID(req.ID)
	if err != nil {
		return nil, ErrInvalidBeaconTaskID
	}
	return task, nil
}

func (rpc *Server) CancelBeaconTask(ctx context.Context, req *clientpb.BeaconTask) (*clientpb.BeaconTask, error) {
	task, err := db.BeaconTaskByID(req.ID)
	if err != nil {
		return nil, ErrInvalidBeaconTaskID
	}
	if task.State == models.PENDING {
		err = db.Session().Model(&models.BeaconTask{}).
			Where("id=?", task.ID).
			Updates(map[string]interface{}{"state": models.CANCELED}).
			Error
		if err != nil {
			beaconRpcLog.Errorf("Database error: %s", err)
			return nil, ErrDatabaseFailure
		}
	} else {
		return task, ErrInvalidBeaconTaskCancelState
	}
	task, err = db.BeaconTaskByID(req.ID)
	if err != nil {
		return nil, ErrInvalidBeaconTaskID
	}
	return task, nil
}

func (rpc *Server) UpdateBeaconIntegrityInformation(ctx context.Context, req *clientpb.BeaconIntegrity) (*commonpb.Empty, error) {
	resp := &commonpb.Empty{}
	beacon, err := db.BeaconByID(req.BeaconID)
	if err != nil || beacon == nil {
		return resp, ErrInvalidBeaconID
	}
	beacon.Integrity = req.Integrity
	err = db.Session().Save(beacon).Error
	if err != nil {
		return resp, rpcError(err)
	}
	return resp, nil
}
