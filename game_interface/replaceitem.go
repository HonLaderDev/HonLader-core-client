package game_interface

import (
	"context"

	game_interface_api "github.com/HonLaderDev/HonLader-core-api/frame/game_interface"
	game_interface_pb "github.com/HonLaderDev/HonLader-core-api/pb/game_control/game_interface"
	protocol_pb "github.com/HonLaderDev/HonLader-core-api/pb/minecraft/protocol"
)

// ReplaceitemPath 指示 replaceitem 时目标物品栏的槽位类型。
type ReplaceitemPath = game_interface_api.ReplaceitemPath

const (
	// ReplacePathInventoryOnly 表示只操作背包槽位。
	ReplacePathInventoryOnly = game_interface_api.ReplacePathInventoryOnly
	// ReplacePathHotbarOnly 表示只操作快捷栏槽位。
	ReplacePathHotbarOnly = game_interface_api.ReplacePathHotbarOnly
	// ReplacePathInventory 表示同时允许背包和快捷栏槽位。
	ReplacePathInventory = game_interface_api.ReplacePathInventory
)

// ReplaceitemInfo 指示要通过 replaceitem 生成的物品的基本信息。
type ReplaceitemInfo = game_interface_api.ReplaceitemInfo

// Replaceitem 是远程 replaceitem 实现。
type Replaceitem struct {
	client game_interface_pb.ReplaceitemServiceClient
}

// ReplaceitemInInventory 对目标实体的物品栏槽位执行 replaceitem 命令。
func (r *Replaceitem) ReplaceitemInInventory(ctx context.Context, target string, path ReplaceitemPath, itemInfo ReplaceitemInfo, method string, blocked bool) error {
	_, err := r.client.ReplaceitemInInventory(ctx, &game_interface_pb.ReplaceitemInInventoryRequest{
		Target: target,
		Path:   string(path),
		ItemInfo: &game_interface_pb.ReplaceitemInfo{
			Name:     itemInfo.Name,
			Count:    uint32(itemInfo.Count),
			MetaData: int32(itemInfo.MetaData),
			Slot:     uint32(itemInfo.Slot),
		},
		Method:  method,
		Blocked: blocked,
	})
	return err
}

// ReplaceitemInContainerAsync 对指定容器方块异步执行 replaceitem 命令。
func (r *Replaceitem) ReplaceitemInContainerAsync(ctx context.Context, blockPos *protocol_pb.BlockPos, itemInfo ReplaceitemInfo, method string) error {
	_, err := r.client.ReplaceitemInContainerAsync(ctx, &game_interface_pb.ReplaceitemInContainerAsyncRequest{
		BlockPos: blockPos,
		ItemInfo: &game_interface_pb.ReplaceitemInfo{
			Name:     itemInfo.Name,
			Count:    uint32(itemInfo.Count),
			MetaData: int32(itemInfo.MetaData),
			Slot:     uint32(itemInfo.Slot),
		},
		Method: method,
	})
	return err
}
