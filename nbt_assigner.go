package client

import (
	"context"
	"fmt"

	nbt_assigner_api "github.com/HonLaderDev/HonLader-core-api/frame/nbt_assigner"
	protocol_pb "github.com/HonLaderDev/HonLader-core-api/pb/minecraft/protocol"
	nbt_assigner_pb "github.com/HonLaderDev/HonLader-core-api/pb/nbt_assigner"
	nbt_console_pb "github.com/HonLaderDev/HonLader-core-api/pb/nbt_assigner/nbt_console"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"google.golang.org/grpc"
)

// NBTAssigner 是远程 NBT 方块放置实现。
type NBTAssigner struct {
	assigner nbt_assigner_pb.NBTAssignerServiceClient
	console  nbt_console_pb.ConsoleServiceClient
}

func newNBTAssigner(conn grpc.ClientConnInterface) *NBTAssigner {
	return &NBTAssigner{
		assigner: nbt_assigner_pb.NewNBTAssignerServiceClient(conn),
		console:  nbt_console_pb.NewConsoleServiceClient(conn),
	}
}

// NewConsole 创建或重置 NBT 操作台。
func (n *NBTAssigner) NewConsole(ctx context.Context, dimensionID uint32, center *protocol_pb.BlockPos) error {
	_, err := n.console.NewConsole(ctx, &nbt_console_pb.NewConsoleRequest{
		DimensionID: dimensionID,
		Center:      center,
	})
	return err
}

// ChangeConsolePosition 切换 NBT 操作台位置。
func (n *NBTAssigner) ChangeConsolePosition(ctx context.Context, dimensionID uint32, center *protocol_pb.BlockPos) error {
	_, err := n.console.ChangeConsolePosition(ctx, &nbt_console_pb.ChangeConsolePositionRequest{
		DimensionID: dimensionID,
		Center:      center,
	})
	return err
}

// PlaceNBTBlock 试图制作一个新的 NBT 方块。
func (n *NBTAssigner) PlaceNBTBlock(ctx context.Context, blockName string, blockStates map[string]any, blockNBT map[string]any) (nbt_assigner_api.PlaceNBTBlockResult, error) {
	states, err := marshalNBTMap(blockStates)
	if err != nil {
		return nbt_assigner_api.PlaceNBTBlockResult{}, err
	}
	blockData, err := marshalNBTMap(blockNBT)
	if err != nil {
		return nbt_assigner_api.PlaceNBTBlockResult{}, err
	}
	resp, err := n.assigner.PlaceNBTBlock(ctx, &nbt_assigner_pb.PlaceNBTBlockRequest{
		BlockName:   blockName,
		BlockStates: states,
		BlockNBT:    blockData,
	})
	if err != nil {
		return nbt_assigner_api.PlaceNBTBlockResult{}, err
	}
	return nbt_assigner_api.PlaceNBTBlockResult{
		CanFast:  resp.CanFast,
		UniqueID: resp.UniqueID,
		Offset:   resp.Offset,
	}, nil
}

func marshalNBTMap(values map[string]any) ([]byte, error) {
	data, err := nbt.MarshalEncoding(values, nbt.NetworkLittleEndian)
	if err != nil {
		return nil, fmt.Errorf("marshal nbt map: %w", err)
	}
	return data, nil
}

var _ nbt_assigner_api.NBTAssigner = (*NBTAssigner)(nil)
