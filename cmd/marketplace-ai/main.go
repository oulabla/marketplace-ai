package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	pb "github.com/oulabla/marketplace-ai/gen/go/api" // импорт сгенерированных файлов
)

type serviceServer struct {
	pb.UserServiceServer
}

func (s *serviceServer) Ping(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	return &pb.CreateUserResponse{
		AccessToken:  "test",
		RefreshToken: "lala",
	}, nil
}

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// gRPC сервер
	grpcAddr := ":50051"
	grpcServer := grpc.NewServer()

	pb.RegisterUserServiceServer(grpcServer, &serviceServer{})

	go func() {
		lis, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			log.Fatalf("failed to listen on %s: %v", grpcAddr, err)
		}
		log.Printf("gRPC server listening on %s", grpcAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC: %v", err)
		}
	}()

	// HTTP JSON Gateway
	gwAddr := ":8080"
	mux := runtime.NewServeMux()

	opts := []grpc.DialOption{grpc.WithInsecure()}
	err := pb.RegisterUserServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts)
	// err := pb.RegisterYourServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts)
	if err != nil {
		log.Fatalf("failed to register gateway: %v", err)
	}

	httpMux := http.NewServeMux()
	httpMux.Handle("/", mux)

	// Swagger JSON
	httpMux.HandleFunc("/swagger/api.swagger.json", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile("gen/swagger/api.swagger.json")
		if err != nil {
			http.Error(w, "swagger not found", 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	// Swagger UI (optional)
	httpMux.HandleFunc("/swagger/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`
<html>
<head><title>Swagger UI</title></head>
<body>
  <redoc spec-url='/swagger/api.swagger.json'></redoc>
  <script src="https://cdn.redoc.ly/redoc/latest/bundles/redoc.standalone.js"></script>
</body>
</html>`))
	})

	log.Printf("HTTP gateway listening on %s", gwAddr)
	if err := http.ListenAndServe(gwAddr, httpMux); err != nil {
		log.Fatalf("failed to serve HTTP: %v", err)
	}
}
