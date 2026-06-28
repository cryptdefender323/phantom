package rpc


import (
	"context"

	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/loot"
)

func (rpc *Server) LootAdd(ctx context.Context, lootReq *clientpb.Loot) (*clientpb.Loot, error) {
	loot, err := loot.GetLootStore().Add(lootReq)
	if err != nil {
		return nil, rpcError(err)
	}
	core.EventBroker.Publish(core.Event{
		EventType: consts.LootAddedEvent,
		Data:      []byte(loot.ID),
	})
	return loot, nil
}

func (rpc *Server) LootRm(ctx context.Context, lootReq *clientpb.Loot) (*commonpb.Empty, error) {
	err := loot.GetLootStore().Rm(lootReq.ID)
	if err != nil {
		return nil, rpcError(err)
	}
	core.EventBroker.Publish(core.Event{
		EventType: consts.LootRemovedEvent,
	})
	return &commonpb.Empty{}, err
}

func (rpc *Server) LootUpdate(ctx context.Context, lootReq *clientpb.Loot) (*clientpb.Loot, error) {
	loot, err := loot.GetLootStore().Update(lootReq)
	if err != nil {
		return nil, rpcError(err)
	}
	core.EventBroker.Publish(core.Event{
		EventType: consts.LootAddedEvent,
	})
	return loot, err
}

func (rpc *Server) LootContent(ctx context.Context, lootReq *clientpb.Loot) (*clientpb.Loot, error) {
	result, err := loot.GetLootStore().GetContent(lootReq.ID, true)
	if err != nil {
		return nil, rpcError(err)
	}
	return result, nil
}

func (rpc *Server) LootAll(ctx context.Context, _ *commonpb.Empty) (*clientpb.AllLoot, error) {
	return loot.GetLootStore().All(), nil
}
