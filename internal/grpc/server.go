package grpc

import (
	"context"
	"fmt"

	"github.com/shipment-tracker/service/internal/models"
	"github.com/shipment-tracker/service/internal/service"
	pb "github.com/shipment-tracker/service/pkg/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ShipmentServer implements the gRPC ShipmentService
type ShipmentServer struct {
	pb.UnimplementedShipmentServiceServer
	shipmentService *service.ShipmentService
}

// NewShipmentServer creates a new gRPC shipment server
func NewShipmentServer(shipmentService *service.ShipmentService) *ShipmentServer {
	return &ShipmentServer{
		shipmentService: shipmentService,
	}
}

// UpdateShipment handles single shipment updates from couriers
func (s *ShipmentServer) UpdateShipment(ctx context.Context, req *pb.ShipmentUpdate) (*pb.UpdateResponse, error) {
	// Convert proto to model
	shipment := protoToModelShipment(req)

	// Update shipment
	if err := s.shipmentService.UpdateShipment(ctx, req.TrackingNumber, shipment); err != nil {
		return &pb.UpdateResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update shipment: %v", err),
		}, nil
	}

	return &pb.UpdateResponse{
		Success:      true,
		Message:      "Shipment updated successfully",
		UpdatedCount: 1,
	}, nil
}

// BatchUpdateShipments handles batch shipment updates from couriers
func (s *ShipmentServer) BatchUpdateShipments(ctx context.Context, req *pb.BatchShipmentUpdate) (*pb.UpdateResponse, error) {
	var successCount int32
	var lastError error

	for _, update := range req.Updates {
		shipment := protoToModelShipment(update)
		if err := s.shipmentService.UpdateShipment(ctx, update.TrackingNumber, shipment); err != nil {
			lastError = err
			continue
		}
		successCount++
	}

	if successCount == 0 && lastError != nil {
		return &pb.UpdateResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update any shipments: %v", lastError),
		}, nil
	}

	message := fmt.Sprintf("Updated %d out of %d shipments", successCount, len(req.Updates))
	if lastError != nil {
		message += fmt.Sprintf(" (some updates failed: %v)", lastError)
	}

	return &pb.UpdateResponse{
		Success:      successCount > 0,
		Message:      message,
		UpdatedCount: successCount,
	}, nil
}

// GetShipmentStatus retrieves the current status of a shipment
func (s *ShipmentServer) GetShipmentStatus(ctx context.Context, req *pb.ShipmentRequest) (*pb.ShipmentResponse, error) {
	shipment, err := s.shipmentService.GetShipment(ctx, req.TrackingNumber)
	if err != nil {
		return &pb.ShipmentResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get shipment: %v", err),
		}, nil
	}

	if shipment == nil {
		return &pb.ShipmentResponse{
			Success: false,
			Message: "Shipment not found",
		}, nil
	}

	return &pb.ShipmentResponse{
		Success: true,
		Message: "Shipment found",
		Shipment: modelToProtoShipment(shipment),
	}, nil
}

// Helper functions for conversion

func protoToModelShipment(proto *pb.ShipmentUpdate) *models.Shipment {
	shipment := &models.Shipment{
		TrackingNumber:         proto.TrackingNumber,
		CourierID:              proto.CourierId,
		Status:                 protoToModelStatus(proto.Status),
		Notes:                  proto.Notes,
		EstimatedDeliveryHours: proto.EstimatedDeliveryHours,
	}

	if proto.CurrentLocation != nil {
		shipment.SetLocation(models.Location{
			Latitude:  proto.CurrentLocation.Latitude,
			Longitude: proto.CurrentLocation.Longitude,
			Address:   proto.CurrentLocation.Address,
			City:      proto.CurrentLocation.City,
			Country:   proto.CurrentLocation.Country,
		})
	}

	return shipment
}

func modelToProtoShipment(model *models.Shipment) *pb.Shipment {
	return &pb.Shipment{
		Id:             model.ID,
		TrackingNumber: model.TrackingNumber,
		CourierId:      model.CourierID,
		Status:         modelToProtoStatus(model.Status),
		CurrentLocation: &pb.Location{
			Latitude:  model.CurrentLocationLat,
			Longitude: model.CurrentLocationLon,
			Address:   model.CurrentLocationAddress,
			City:      model.CurrentLocationCity,
			Country:   model.CurrentLocationCountry,
		},
		Notes:                  model.Notes,
		EstimatedDeliveryHours: model.EstimatedDeliveryHours,
		CreatedAt:              timestamppb.New(model.CreatedAt),
		UpdatedAt:              timestamppb.New(model.UpdatedAt),
	}
}

func protoToModelStatus(status pb.ShipmentStatus) models.ShipmentStatus {
	switch status {
	case pb.ShipmentStatus_PENDING:
		return models.StatusPending
	case pb.ShipmentStatus_PICKED_UP:
		return models.StatusPickedUp
	case pb.ShipmentStatus_IN_TRANSIT:
		return models.StatusInTransit
	case pb.ShipmentStatus_OUT_FOR_DELIVERY:
		return models.StatusOutForDelivery
	case pb.ShipmentStatus_DELIVERED:
		return models.StatusDelivered
	case pb.ShipmentStatus_FAILED:
		return models.StatusFailed
	case pb.ShipmentStatus_RETURNED:
		return models.StatusReturned
	default:
		return models.StatusUnknown
	}
}

func modelToProtoStatus(status models.ShipmentStatus) pb.ShipmentStatus {
	switch status {
	case models.StatusPending:
		return pb.ShipmentStatus_PENDING
	case models.StatusPickedUp:
		return pb.ShipmentStatus_PICKED_UP
	case models.StatusInTransit:
		return pb.ShipmentStatus_IN_TRANSIT
	case models.StatusOutForDelivery:
		return pb.ShipmentStatus_OUT_FOR_DELIVERY
	case models.StatusDelivered:
		return pb.ShipmentStatus_DELIVERED
	case models.StatusFailed:
		return pb.ShipmentStatus_FAILED
	case models.StatusReturned:
		return pb.ShipmentStatus_RETURNED
	default:
		return pb.ShipmentStatus_UNKNOWN
	}
}
