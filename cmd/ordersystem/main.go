package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joaojorgedosanjos/clean-architecture-orders/graph"
	"github.com/joaojorgedosanjos/clean-architecture-orders/internal/infra/database"
	"github.com/joaojorgedosanjos/clean-architecture-orders/internal/infra/grpc/pb"
	"github.com/joaojorgedosanjos/clean-architecture-orders/internal/infra/grpc/service"
	"github.com/joaojorgedosanjos/clean-architecture-orders/internal/infra/web"
	"github.com/joaojorgedosanjos/clean-architecture-orders/internal/usecase"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Conexão com o Banco de Dados
	dbConfig := "host=db port=5432 user=root password=root dbname=orders sslmode=disable"
	db, err := sql.Open("postgres", dbConfig)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// 2. Injeção de Dependências
	orderRepository := database.NewOrderRepository(db)
	createOrderUseCase := usecase.NewCreateOrderUseCase(orderRepository)
	listOrdersUseCase := usecase.NewListOrdersUseCase(orderRepository)

	// 3. Subir Servidor REST (Porta 8000)
	webOrderHandler := web.NewWebOrderHandler(*createOrderUseCase, *listOrdersUseCase)
	http.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			webOrderHandler.Create(w, r)
		} else if r.Method == http.MethodGet {
			webOrderHandler.List(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	go func() {
		fmt.Println("Starting Web server on port 8000")
		if err := http.ListenAndServe(":8000", nil); err != nil {
			log.Fatalf("Failed to start Web server: %v", err)
		}
	}()

	// 4. Subir Servidor gRPC (Porta 50051)
	grpcServer := grpc.NewServer()
	orderService := service.NewOrderService(*createOrderUseCase, *listOrdersUseCase)
	pb.RegisterOrderServiceServer(grpcServer, orderService)
	reflection.Register(grpcServer)

	go func() {
		fmt.Println("Starting gRPC server on port 50051")
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("Failed to listen on gRPC port: %v", err)
		}
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	// 5. Subir Servidor GraphQL (Porta 8080)
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		CreateOrderUseCase: *createOrderUseCase,
		ListOrdersUseCase:  *listOrdersUseCase,
	}}))

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	fmt.Println("Starting GraphQL server on port 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start GraphQL server: %v", err)
	}
}
