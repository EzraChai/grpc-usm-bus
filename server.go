package main

import (
	"math/rand/v2"
	"net"
	"sync"
	"time"

	pb "github.com/ezrachai/usm-bus/usmbus-grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Location represents a bus location
type Location struct {
    BusID     string
	RouteID   string
    Latitude  float64
    Longitude float64
    UpdatedAt time.Time
}

type server struct {
	pb.UnimplementedUSMBusServer
}

var busLocations = make(map[string]Location)
var mu sync.RWMutex // protect concurrent access

var busIDs = []string{"B1", "B2", "B3", "B4", "B5", "B6", "B7", "B8"}
var routeIDs = []string{"A", "B", "C", "D", "E"}



func (s *server) GetLocations(_ *pb.NoParams, stream grpc.ServerStreamingServer[pb.LocationsResponse]) error {
	ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-stream.Context().Done():
            return nil
        case <-ticker.C:
            mu.RLock()
            buses := make([]*pb.BusLocation, 0, 10)
			for i := 0; i < 10; i++ {
				buses = append(buses, &pb.BusLocation{
					BusId: busIDs[rand.IntN(len(busIDs))], // random bus ID
					RouteId: routeIDs[rand.IntN(len(routeIDs))], // random route ID
					Latitude:  5.4000 + rand.Float64()*0.05,  // random near USM
					Longitude: 100.3000 + rand.Float64()*0.05,
				})
			}
            mu.RUnlock()


            err := stream.Send(&pb.LocationsResponse{Buses: buses})
            if err != nil {
                return err
            }
        }
	}
}
func (s *server) GetLocationsByRoute(location *pb.GetLocationsByRouteRequest,stream grpc.ServerStreamingServer[pb.LocationsResponse]) error {
	return status.Errorf(codes.Unimplemented, "method GetLocationsByRoute not implemented")
}

func main() {

	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer lis.Close()

	s := grpc.NewServer()
	pb.RegisterUSMBusServer(s, &server{})

	err = s.Serve(lis)
	if err != nil {
		panic(err)
	}
}
